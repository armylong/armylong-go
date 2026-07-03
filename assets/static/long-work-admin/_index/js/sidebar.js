import Sidebar from '/static/_common/admin/sidebar.js';

// 创建侧边栏实例
const sidebar = new Sidebar({
  namespace: 'long-work-admin',
  title: '工作管理',
  subTitle: 'ArmyLong Work',
  icon: '⚡',
  themeColor: '#2563eb',
  items: [
    {
      type: 'static',
      id: 'welcome',
      label: '欢迎',
      icon: '🏠',
      href: '/static/long-work-admin/',
      items: []
    },
    {
      type: 'static',
      id: 'user-manage',
      label: '用户管理',
      icon: '',
      href: '/static/long-work-admin/user-manage/',
      items: []
    },
    {
      type: 'static',
      id: 'work-manage',
      label: '工作管理',
      icon: '',
      href: '/static/long-work-admin/work-manage/',
      items: []
    },
  ]
});

export { sidebar };
