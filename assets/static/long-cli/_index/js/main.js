import { Auth } from '/static/_common/auth.js';
import { longCli } from '/static/_common/long-cli.js';

document.addEventListener('DOMContentLoaded', () => {
    if (!Auth.isAuthenticated()) {
        window.location.href = '/';
        return;
    }

    const container = document.getElementById('cliContainer');
    longCli.init(container);
});

window.addEventListener('beforeunload', () => {
    longCli.destroy();
});
