let ws = null;
let username = '';

function joinChat() {
    username = document.getElementById('usernameInput').value.trim();

    if (!username) {
        alert('Пожалуйста, введите ваше имя');
        return;
    }

    // Показываем чат, скрываем экран входа
    document.getElementById('loginScreen').style.display = 'none';
    document.getElementById('chatContainer').style.display = 'flex';

    // Активируем поле ввода
    document.getElementById('messageInput').disabled = false;
    document.getElementById('sendButton').disabled = false;

    // Подключаемся к WebSocket
    connectWebSocket();

    // Фокус на поле ввода
    document.getElementById('messageInput').focus();
}

function connectWebSocket() {
    // Определяем адрес WebSocket сервера
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const wsUrl = protocol + '//' + window.location.hostname + ':8080/ws?username=' + encodeURIComponent(username);

    ws = new WebSocket(wsUrl);

    ws.onopen = function() {
        addSystemMessage('Подключено к чату');
    };

    ws.onmessage = function(event) {
        const message = JSON.parse(event.data);

        switch(message.type) {
            case 'message':
                addChatMessage(message.username, message.content, message.time, message.username === username);
                break;
            case 'user_joined':
            case 'user_left':
                addSystemMessage(message.content);
                break;
        }
    };

    ws.onclose = function() {
        addSystemMessage('Отключено от чата');
    };

    ws.onerror = function(error) {
        addSystemMessage('Ошибка подключения: ' + error);
    };
}

function addChatMessage(user, text, time, isMyMessage = false) {
    const messagesDiv = document.getElementById('chatMessages');
    const messageDiv = document.createElement('div');

    messageDiv.className = 'message ' + (isMyMessage ? 'my-message' : 'other-message');
    messageDiv.innerHTML = `
        <div><strong>${user}</strong></div>
        <div>${text}</div>
        <div class="message-time">${time}</div>
    `;

    messagesDiv.appendChild(messageDiv);
    messagesDiv.scrollTop = messagesDiv.scrollHeight;
}

function addSystemMessage(text) {
    const messagesDiv = document.getElementById('chatMessages');
    const messageDiv = document.createElement('div');

    messageDiv.className = 'message system-message';
    messageDiv.textContent = text;

    messagesDiv.appendChild(messageDiv);
    messagesDiv.scrollTop = messagesDiv.scrollHeight;
}

function sendMessage() {
    const input = document.getElementById('messageInput');
    const message = input.value.trim();

    if (message && ws && ws.readyState === WebSocket.OPEN) {
        ws.send(message);
        input.value = '';
    }
}

// Обработчики событий
document.getElementById('messageInput').addEventListener('keypress', function(e) {
    if (e.key === 'Enter') {
        sendMessage();
    }
});

// Автофокус на поле имени при загрузке
window.onload = function() {
    document.getElementById('usernameInput').focus();
};