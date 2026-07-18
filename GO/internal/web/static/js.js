function renderStatus(event) {
    if (!event.detail.successful) return;
    
    // Парсим ответ
    const data = JSON.parse(event.detail.xhr.responseText);
    
    // Вставляем красиво
    const ul = event.target;
    ul.innerHTML = `
        <li class="dropdown-item d-flex align-items-center">
            <span class="badge bg-success me-2">ON</span>
            <span>${data.message}</span>
        </li>
    `;
}