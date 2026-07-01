new Sidebar({
  namespace: 'long-work',           // 总缓存键名
  title: '工作管理',
  subTitle: '工作管理',
  icon: '图片链接', 
  themeColor: '#2563eb',    // 主题色
  items: [
    {
      type: 'static',
      id: 'welcome', 
      label: '欢迎', 
      icon: '图片链接', 
      href: '/long-work/_index/',
      cacheKey: '',  // 不需要缓存
      items: []  // 没有子菜单，空数组
    },
    {
      type: 'dynamic', // 动态菜单
      cacheKey: 'work-list',  // 当前菜单的缓存键名, 主要存子项列表
      api: `/api/work/list`,
      transform: (data) => data.map(item => ({
          id: `work-${item.id}`,
          label: item.name,
          icon: '图片链接', 
          href: `/long-work/work/detail.html?id=${item.id}`,
          items: [  // 一级工作菜单下的二级任务列表, 也可以是静态+动态菜单拼接
            {type: 'static'},
            {type: 'dynamic'},
          ],
          // 二级菜单也可以有 dynamic（三级菜单）
        }))
    },
    { 
      type: 'static',
      id: 'welcome2', 
      label: '欢迎2', 
      icon: '图片链接', 
      href: '/long-work/_index2/',
      cacheKey: '',  // 不需要缓存
      items: [  // 有子菜单，子菜单列表
        {
          type: 'static',
          id: 'welcome2-1', 
          label: '欢迎2-1', 
          icon: '图片链接', 
          href: '/long-work/_index2-1/',
          cacheKey: '',  // 不需要缓存
          items: []  // 没有子项，空数组
        }
      ]
    }
  ]
});