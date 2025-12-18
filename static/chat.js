let username = '';
let lastMessageId = 0;
let typingTimeout = null;

function initChat(user) {
    username = user;
    loadMessages();
    loadUsers();
    scrollToBottom();
    
    // Auto-refresh
    setInterval(() => {
        loadMessages();
        loadUsers();
    }, 1000);
    
    // Event listeners
    document.getElementById('messageInput').addEventListener('keypress', function(e) {
        if (e.key === 'Enter') {
            sendMessage();
        }
    });
    
    document.getElementById('messageInput').addEventListener('input', handleTyping);
}

function scrollToBottom() {
    const messagesDiv = document.getElementById('messages');
    messagesDiv.scrollTop = messagesDiv.scrollHeight;
}

function formatMessage(msg) {
    let className = 'message';
    if (msg.sender === username) {
        className += ' my-message';
    } else if (msg.type === 'system') {
        className += ' system-message';
    } else if (msg.type === 'typing') {
        className += ' typing-message';
    } else if (msg.type === 'join') {
        className += ' join-message';
    } else if (msg.type === 'leave') {
        className += ' leave-message';
    } else {
        className += ' other-message';
    }
    
    return '<div class="' + className + '">' +
           '<div class="sender">' + (msg.type === 'typing' ? '' : msg.sender) + '</div>' +
           '<div>' + msg.content + '</div>' +
           (msg.type !== 'typing' ? '<div class="time">' + msg.timestamp + '</div>' : '') +
           '</div>';
}

async function loadMessages() {
    try {
        const response = await fetch('/api/messages?since=' + lastMessageId);
        const data = await response.json();
        
        if (data.messages && data.messages.length > 0) {
            const messagesDiv = document.getElementById('messages');
            let hasNewMessages = false;
            
            data.messages.forEach(msg => {
                if (msg.id > lastMessageId) {
                    lastMessageId = msg.id;
                    hasNewMessages = true;
                    messagesDiv.innerHTML += formatMessage(msg);
                }
            });
            
            if (hasNewMessages) {
                const messagesDiv = document.getElementById('messages');
                const isNearBottom = messagesDiv.scrollHeight - messagesDiv.clientHeight - messagesDiv.scrollTop < 100;
                if (isNearBottom) {
                    scrollToBottom();
                }
            }
        }
    } catch (error) {
        console.error('Error loading messages:', error);
    }
}

async function loadUsers() {
    try {
        const response = await fetch('/api/users');
        const data = await response.json();
        
        if (data.users) {
            const userList = document.getElementById('userList');
            const userCount = document.getElementById('userCount');
            const typingIndicator = document.getElementById('typingIndicator');
            
            userList.innerHTML = '';
            userCount.textContent = data.users.length;
            
            let typingUsers = [];
            
            data.users.forEach(user => {
                const li = document.createElement('li');
                li.className = 'user-item';
                
                const nameSpan = document.createElement('span');
                nameSpan.textContent = user.name;
                li.appendChild(nameSpan);
                
                if (user.typing && user.name !== username) {
                    li.classList.add('typing');
                    typingUsers.push(user.name);
                    
                    const typingSpan = document.createElement('span');
                    typingSpan.className = 'typing-indicator';
                    typingSpan.textContent = 'typing...';
                    li.appendChild(typingSpan);
                }
                
                userList.appendChild(li);
            });
            
            // Update typing indicator
            if (typingUsers.length > 0) {
                if (typingUsers.length === 1) {
                    typingIndicator.innerHTML = '<em>' + typingUsers[0] + ' is typing...</em>';
                } else {
                    typingIndicator.innerHTML = '<em>' + typingUsers.join(', ') + ' are typing...</em>';
                }
            } else {
                typingIndicator.innerHTML = '';
            }
        }
    } catch (error) {
        console.error('Error loading users:', error);
    }
}

async function sendMessage() {
    const input = document.getElementById('messageInput');
    const message = input.value.trim();
    
    if (message === '') return;
    
    try {
        const response = await fetch('/send', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/x-www-form-urlencoded',
            },
            body: 'message=' + encodeURIComponent(message)
        });
        
        if (response.ok) {
            input.value = '';
            input.focus();
            sendTypingStatus(false);
            loadMessages();
        }
    } catch (error) {
        console.error('Error sending message:', error);
    }
}

async function sendTypingStatus(isTyping) {
    try {
        await fetch('/typing', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/x-www-form-urlencoded',
            },
            body: 'typing=' + (isTyping ? 'true' : 'false')
        });
    } catch (error) {
        console.error('Error sending typing status:', error);
    }
}

function handleTyping() {
    const input = document.getElementById('messageInput');
    const message = input.value.trim();
    const isTyping = message.length > 0;
    
    if (typingTimeout) {
        clearTimeout(typingTimeout);
    }
    
    sendTypingStatus(isTyping);
    
    typingTimeout = setTimeout(() => {
        if (input.value.trim() === '') {
            sendTypingStatus(false);
        }
    }, 2000);
}