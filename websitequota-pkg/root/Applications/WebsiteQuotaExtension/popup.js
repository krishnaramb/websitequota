async function loadStats() {
    try {
        // We assume your Go daemon has an endpoint /stats
        // If not, we can use /usage with a GET request or similar
        const response = await fetch("http://127.0.0.1:8787/stats");
        const data = await response.json();
        
        const container = document.getElementById('stats-container');
        container.innerHTML = '';

        if (data.length === 0) {
            container.innerHTML = '<p style="font-size:12px; color:#666;">No activity tracked yet.</p>';
            return;
        }

        data.forEach(item => {
            const percentage = Math.min((item.used / item.quota) * 100, 100);
            const isOver = item.used >= item.quota;
            
            const row = document.createElement('div');
            row.className = 'stat-row';
            row.innerHTML = `
                <div class="label-group">
                    <span>${item.domain}</span>
                    <span>${Math.floor(item.used / 60)}m / ${Math.floor(item.quota / 60)}m</span>
                </div>
                <div class="bar-bg">
                    <div class="bar-fill ${isOver ? 'over-quota' : ''}" style="width: ${percentage}%"></div>
                </div>
            `;
            container.appendChild(row);
        });
    } catch (err) {
        document.getElementById('stats-container').innerText = "Daemon not reachable.";
    }
}

document.addEventListener('DOMContentLoaded', loadStats);