# Ubuntu 22.04 安装 K8s 全流程（kubeadm）

> **拓扑**：1 master + 2 node，标准服务器（root 登录操作）
>
> **版本**：Kubernetes v1.30 + containerd + flannel
>
> **阅读方法**：按章节顺序执行，每章末尾有「验证」，全绿再进下一章。
> 标注 `【三台都执行】` 的章节，在三台服务器上各跑一遍。

---

## 〇、服务器规划

| 主机名 | IP | 角色 | 建议配置 |
|---|---|---|---|
| k8s1 | 192.168.1.81 | master | 2C4G，磁盘 40G+ |
| k8s2 | 192.168.1.82 | node | 2C4G，磁盘 40G+ |
| k8s3 | 192.168.1.83 | node | 2C4G，磁盘 40G+ |

- 网关：192.168.1.1（按实际环境改）
- 三台在同一局域网内（能互相 ping 通）

---

## 一、网络配置（静态 IP）

> k8s 节点 IP 必须固定，DHCP 换 IP 会导致节点失联。

### 1.1 先看网卡名

```bash
ip a
# 找到有流量的以太网卡，名字类似 enp0s3 / ens33 / eth0，下文以 enp0s3 为准
# 同时确认网关：ip route | grep default   →  via 192.168.1.1
```

### 1.2 写 netplan 配置（三台各自执行，IP 换成自己的）

```bash
cat > /etc/netplan/00-installer-config.yaml <<'EOF'
network:
  version: 2
  renderer: networkd
  ethernets:
    enp0s3:                        # ← 换成 1.1 查到的网卡名
      dhcp4: no
      addresses: [192.168.1.81/24] # ← 本机 IP，k8s2 用 .82，k8s3 用 .83
      routes:
        - to: default
          via: 192.168.1.1         # ← 本环境网关
      nameservers:
        addresses: [223.5.5.5, 114.114.114.114]
EOF

chmod 600 /etc/netplan/00-installer-config.yaml   # 权限必须收紧，否则每次警告
netplan apply
```

> 若出现 `WARNING: Cannot call Open vSwitch` —— 无害，忽略。

### 1.3 验证

```bash
ip a show enp0s3      # IP 正确
ping -c 2 192.168.1.1 # 通网关
ping -c 2 baidu.com   # 通外网（说明 DNS 也正常）
```

---

## 二、主机名与 hosts

### 2.1 设置主机名（三台各一次）

```bash
# k8s1 上执行
hostnamectl set-hostname k8s1
# k8s2 上执行
hostnamectl set-hostname k8s2
# k8s3 上执行
hostnamectl set-hostname k8s3
```

> 主机名只能小写字母、数字、中划线。k8s 要求集群内主机名唯一。

### 2.2 配 hosts（三台内容完全相同）

```bash
cat >> /etc/hosts <<'EOF'
192.168.1.81 k8s1
192.168.1.82 k8s2
192.168.1.83 k8s3
EOF

# 顺手处理本机回环行（避免 sudo 时报「无法解析主机」）
sed -i "s/^127.0.1.1.*/127.0.1.1 $(hostname)/" /etc/hosts
```

### 2.3 验证（任意一台）

```bash
ping -c 2 k8s1 && ping -c 2 k8s2 && ping -c 2 k8s3
```

---

## 三、免密 SSH 登录（管理机 → 三台）

> 管理机指你日常操作的电脑（Mac/Windows），下文以 Mac 为例。

### 3.1 管理机上生成密钥（已有可跳过）

```bash
ssh-keygen -t rsa -b 4096
# 一路回车，不设 passphrase
```

### 3.2 分发公钥到三台

```bash
ssh-copy-id root@192.168.1.81
ssh-copy-id root@192.168.1.82
ssh-copy-id root@192.168.1.83
# 每次输入最后一次密码
```

### 3.3 配置 SSH 别名（管理机的 ~/.ssh/config）

```
Host k8s1
  HostName 192.168.1.81
  User root
Host k8s2
  HostName 192.168.1.82
  User root
Host k8s3
  HostName 192.168.1.83
  User root
```

### 3.4 验证（管理机）

```bash
ssh k8s1 hostname   # 输出 k8s1，且不要密码 → 成功
ssh k8s2 hostname
ssh k8s3 hostname
```

### 3.5 批量执行技巧（后面章节会用到）

```bash
# 一条命令在三台上都执行：
for h in k8s1 k8s2 k8s3; do
  echo "===== $h ====="; ssh $h "命令放这里"
done
```

---

## 四、系统基础配置 【三台都执行】

### 4.1 关闭 swap（kubelet 硬性要求）

```bash
swapoff -a
sed -ri 's/.*swap.*/#&/' /etc/fstab
free -h | grep -i swap    # 无输出 = 关干净了
```

### 4.2 内核模块 + 网桥参数

```bash
cat <<EOF | tee /etc/modules-load.d/k8s.conf
overlay
br_netfilter
EOF
modprobe overlay
modprobe br_netfilter

cat <<EOF | tee /etc/sysctl.d/k8s.conf
net.bridge.bridge-nf-call-iptables  = 1
net.bridge.bridge-nf-call-ip6tables = 1
net.ipv4.ip_forward                 = 1
EOF
sysctl --system
```

### 4.3 时间同步 + 关闭防火墙

```bash
apt-get update
apt-get install -y chrony
systemctl enable --now chrony
timedatectl   # 确认 NTP synchronized: yes

ufw disable
```

### 4.4 验证

```bash
free -h | grep -i swap                    # 无输出
lsmod | grep -E 'overlay|br_netfilter'    # 各有一行
sysctl net.bridge.bridge-nf-call-iptables # 值为 1
```

> 用 3.5 的批量循环一次跑完三台的 4.1~4.3 更省事。

---

## 五、容器运行时 containerd 【三台都执行】

### 5.1 安装并生成默认配置

```bash
apt-get install -y containerd
mkdir -p /etc/containerd          # containerd 2.x 安装后不会自动创建该目录，必须手动建
containerd config default | tee /etc/containerd/config.toml
```

### 5.2 两处关键修改（新手 90% 的坑都在这）

```bash
# ① 改用 systemd 管理 cgroup（不改 kubelet 起不来）
sed -i 's/SystemdCgroup = false/SystemdCgroup = true/' /etc/containerd/config.toml

# ② 沙箱镜像换国内源（不改 init 时拉镜像卡死）
# 注意：containerd 2.x 是 v3 配置格式，写法与旧版不同（pinned_images 段，单引号）
sed -i "s#sandbox = 'registry.k8s.io/pause:3.10.1'#sandbox = 'registry.aliyuncs.com/google_containers/pause:3.10.1'#" /etc/containerd/config.toml

systemctl restart containerd
systemctl enable containerd
```

### 5.3 验证

```bash
grep -nE "SystemdCgroup = true|google_containers/pause" /etc/containerd/config.toml
# 必须两条都有输出：
#   xxx:      SystemdCgroup = true
#   xxx:      sandbox = 'registry.aliyuncs.com/google_containers/pause:3.10.1'

systemctl status containerd --no-pager | head -3
# active (running)
```

> 若 grep 无输出：先确认 `/etc/containerd/config.toml` 文件存在（5.1 的 mkdir 没执行 tee 会报 No such file or directory）。

---

## 六、kubeadm 三件套 【三台都执行】

```bash
apt-get install -y apt-transport-https ca-certificates curl gpg
mkdir -p /etc/apt/keyrings

# 阿里云 k8s 源（国内环境必需）
curl -fsSL https://mirrors.aliyun.com/kubernetes-new/core/stable/v1.30/deb/Release.key |
  gpg --dearmor -o /etc/apt/keyrings/kubernetes-apt-keyring.gpg

echo "deb [signed-by=/etc/apt/keyrings/kubernetes-apt-keyring.gpg] https://mirrors.aliyun.com/kubernetes-new/core/stable/v1.30/deb/ /" |
  tee /etc/apt/sources.list.d/kubernetes.list

apt-get update
apt-get install -y kubelet kubeadm kubectl
apt-mark hold kubelet kubeadm kubectl   # 锁版本，防 apt upgrade 意外升级
```

验证：

```bash
kubeadm version   # 能输出版本号即可
```

---

## 七、初始化 master（只在 k8s1 上执行）

### 7.1 （可选但推荐）预拉取镜像，提前暴露网络问题

```bash
kubeadm config images pull \
  --image-repository=registry.aliyuncs.com/google_containers
# 全部 [OK] 再继续；卡住说明网络/源有问题
# 若卡住换: kubeadm config images pull --image-repository=m.daocloud.io/registry.k8s.io
```

### 7.2 初始化

```bash
kubeadm init \
  --apiserver-advertise-address=192.168.1.81 \
  --pod-network-cidr=10.244.0.0/16 \
  --image-repository=registry.aliyuncs.com/google_containers   
# 若卡住换: --image-repository=m.daocloud.io/registry.k8s.io
```

- `--pod-network-cidr=10.244.0.0/16`：Pod 网段，**必须和第八章 flannel 的网段一致**
- `--apiserver-advertise-address`：apiserver 对外通告的地址，填 k8s1 本机 IP

成功标志（结尾会打印）：

```
Your Kubernetes control-plane has initialized successfully!
...
kubeadm join 192.168.1.81:6443 --token xxxxxx \
  --discovery-token-ca-cert-hash sha256:xxxxxx
```

> ★ 把这段 `kubeadm join ...` **复制保存下来**，第九章 node 加入要用。
> 忘了保存也没关系，随时可在 k8s1 上重新生成（见 9.2）。

### 7.3 配置 kubectl

```bash
mkdir -p $HOME/.kube
cp -i /etc/kubernetes/admin.conf $HOME/.kube/config
chown $(id -u):$(id -g) $HOME/.kube/config
```

### 7.4 验证（此时 master 是 NotReady，属正常）

```bash
kubectl get nodes
# NAME   STATUS     ROLES           AGE   VERSION
# k8s1   NotReady   control-plane   1m    v1.30.x
```

> NotReady 是因为还没装 CNI（下一章装完变 Ready）。

---

## 八、安装 CNI 网络（flannel，只在 k8s1 上执行）

```bash
kubectl apply -f https://github.com/flannel-io/flannel/releases/latest/download/kube-flannel.yml
```

> 国内拉不动 GitHub 时，用加速代理地址：
> `kubectl apply -f https://ghfast.top/https://github.com/flannel-io/flannel/releases/latest/download/kube-flannel.yml`

等待所有组件起来：

```bash
kubectl get pods -n kube-flannel
# 等 coredns 等全部 Running：
kubectl get pods -n kube-system
```

验证 master 变 Ready：

```bash
kubectl get nodes
# k8s1   Ready    control-plane   ...
```

---

## 九、node 加入集群（k8s2、k8s3 上执行）

### 9.1 执行 join

```bash
# 用第七章保存的 join 命令，在 k8s2 和 k8s3 上各执行一次：
kubeadm join 192.168.1.81:6443 --token xxxxxx \
  --discovery-token-ca-cert-hash sha256:xxxxxx
```

### 9.2 join 命令丢了/过期了（默认 24 小时有效）

在 **k8s1** 上重新生成，拿新命令去 node 上执行：

```bash
kubeadm token create --print-join-command
```

### 9.3 验证（k8s1 上）

```bash
kubectl get nodes -o wide
# NAME   STATUS   ROLES           ...   INTERNAL-IP
# k8s1   Ready    control-plane   ...   192.168.1.81
# k8s2   Ready    <none>          ...   192.168.1.82
# k8s3   Ready    <none>          ...   192.168.1.83
# 三台都 Ready = 集群搭建完成 🎉
```

> node 刚加入时 NotReady 几十秒到一两分钟（等 flannel 的 Pod 起来），属正常，别急。

---

## 十、（可选）管理机上直接用 kubectl

把 master 的 kubeconfig 拷到管理机，以后不用 ssh 进 k8s1 操作：

```bash
# 管理机上
mkdir -p ~/.kube
scp k8s1:/etc/kubernetes/admin.conf ~/.kube/config

# 验证
kubectl get nodes
```

> 注意：admin.conf 是管理员全权限凭据，管理机要保管好。

---

## 十一、部署测试应用（验收集群）

### 11.1 起一个 nginx

```bash
kubectl create deployment nginx --image=registry.aliyuncs.com/google_containers/nginx:alpine
```

> 直接用 `nginx` 官方镜像拉不动时，换上面的阿里云地址。

### 11.2 用 NodePort 暴露

```bash
kubectl expose deployment nginx --port=80 --type=NodePort
kubectl get svc nginx
# NAME    TYPE       CLUSTER-IP    PORT(S)        ...
# nginx   NodePort   10.96.x.x     80:31234/TCP   ...
```

### 11.3 验证（任意一台服务器 IP + 上面的 31234 端口）

```bash
curl -I http://192.168.1.82:31234
# HTTP/1.1 200 OK → 全链路通：拉镜像、调度、kube-proxy 转发全部正常
```

### 11.4 收尾清理

```bash
kubectl delete deployment nginx
kubectl delete svc nginx
```

---

## 十二、常见问题 FAQ

**Q1：init 报 `[ERROR Swap]: running with swap on`**
→ 第四章 4.1 没做干净，`free -h` 检查。

**Q2：kubelet 起不来 / `failed to start Kubelet`**
→ `journalctl -u kubelet --no-pager | tail -30` 看日志；最常见是 containerd 的 `SystemdCgroup` 没改（第五章 5.2①）。

**Q3：init 卡在拉镜像 / `ImagePullBackOff`，pause 镜像拉不动**
→ containerd 的 sandbox 镜像没换国内源（第五章 5.2②），改完 `systemctl restart containerd`。

**Q4：node 一直 NotReady**
→ `kubectl get pods -n kube-flannel` 看 flannel 起没起；flannel 没起多半是 kube-flannel.yml 没拉全或网段和 init 的 `--pod-network-cidr` 不一致（必须都是 10.244.0.0/16）。

**Q5：join 报 token 过期**
→ 第九章 9.2，master 上 `kubeadm token create --print-join-command` 生成新的。

**Q6：join 报 `x509: certificate is valid for ...`**
→ init 时 `--apiserver-advertise-address` 填的 IP 和 node 实际连接的地址不一致，检查是不是填了别的网卡 IP。

**Q7：join 报 6443 拒绝连接**
→ k8s1 上 `ss -lntp | grep 6443` 确认 apiserver 活着；再查网关/防火墙是否放行 6443。

**Q8：想推倒重来**
→ 在所有节点上执行：

```bash
kubeadm reset
rm -rf /etc/cni/net.d /var/lib/cni $HOME/.kube/config
# master 重装前再清理：
rm -rf /var/lib/etcd
```

然后从第七章重新开始。

---

## 十三、集群装好之后

进入业务部署阶段，参考同目录文档：

- **[01-起步方案.md](./01-起步方案.md)**：装 ingress-nginx 网关、部署业务服务、配置 DNS、发布流程
- **[02-业务起来后的生产方案.md](./02-业务起来后的生产方案.md)**：业务量上来后的升级路线
- **k8s-demo.yaml**：业务服务 YAML 样例（Deployment + Service + Ingress）
