import { Auth } from '/static/_common/auth.js';
import { longCli } from '/static/_common/long-cli.js';

document.addEventListener('DOMContentLoaded', () => {
    const container = document.getElementById('cliContainer');
    longCli.init(container);
});

window.addEventListener('beforeunload', () => {
    longCli.destroy();
});
