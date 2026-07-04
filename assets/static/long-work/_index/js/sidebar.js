import Sidebar from '/static/_common/admin/sidebar.js';

// 创建侧边栏实例
const sidebar = new Sidebar({
  namespace: 'long-work',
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
      href: '/static/long-work/',
      items: []
    },
    {
      type: 'dynamic',
      cacheKey: 'work-list',
      api: '/long_work/workList',
      transform: (data) => data.list.map(item => ({
        id: `work-${item.work_id}`,
        label: item.name,
        icon: '📋',
        href: `/static/long-work/work-detail/?work_id=${item.work_id}`,
        items: []
      }))
    }
  ]
});

export { sidebar };
