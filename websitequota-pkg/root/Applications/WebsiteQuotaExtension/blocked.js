document.addEventListener('DOMContentLoaded', () => {
    // 1. Get the domain from the URL parameter (?d=youtube.com)
    const urlParams = new URLSearchParams(window.location.search);
    const domain = urlParams.get('d');

    // 2. Update the UI safely
    if (domain) {
        const domainSpan = document.getElementById('domainName');
        domainSpan.textContent = domain;
    }
});