import { StatusCards } from '/static/long-work/_common/status-cards.js';
import { sidebar } from './sidebar.js';

const statusCards = new StatusCards({
  workId: 0,
  onStatusChange: () => {
    sidebar.refresh('work-list');
  },
});

export { statusCards };
