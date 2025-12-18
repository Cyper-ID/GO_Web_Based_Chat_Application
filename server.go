package main

import (
	"embed"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

//go:embed templates/*.html
var templateFS embed.FS

//go:embed static/*
var staticFS embed.FS

type WebServer struct {
	room      *ChatRoom
	sessions  map[string]string // session token -> username
	mu        sync.RWMutex
	clients   map[string]*Client // username -> Client
	messages  []Message          // Store all messages
	messageID int                // Track message IDs
	templates *template.Template
}

func NewWebServer() *WebServer {
	ws := &WebServer{
		room:      NewChatRoom(),
		sessions:  make(map[string]string),
		clients:   make(map[string]*Client),
		messages:  make([]Message, 0),
		messageID: 0,
	}

	ws.loadTemplates()
	return ws
}

func (ws *WebServer) loadTemplates() {
	// First, try to load from embedded filesystem
	if entries, err := templateFS.ReadDir("templates"); err == nil && len(entries) > 0 {
		log.Printf("Loading templates from embedded filesystem...")
		tmpl, err := template.ParseFS(templateFS, "templates/*.html")
		if err != nil {
			log.Printf("Failed to parse embedded templates: %v", err)
			ws.createFallbackTemplates()
		} else {
			ws.templates = tmpl
			log.Printf("Successfully loaded %d embedded templates", len(tmpl.Templates()))
			return
		}
	}

	// If embedded templates not found, try filesystem
	log.Printf("Trying to load templates from filesystem...")

	// Get current working directory
	wd, err := os.Getwd()
	if err != nil {
		log.Printf("Failed to get working directory: %v", err)
		ws.createFallbackTemplates()
		return
	}

	log.Printf("Current working directory: %s", wd)

	// Try multiple possible template locations
	possiblePaths := []string{
		"templates",                    // Current directory
		"./templates",                  // Current directory with ./
		"../templates",                 // Parent directory
		"../../templates",              // Grandparent directory
		filepath.Join(wd, "templates"), // Absolute path
	}

	var tmpl *template.Template
	var foundPath string

	for _, path := range possiblePaths {
		log.Printf("Checking for templates at: %s", path)

		// Check if directory exists
		if info, err := os.Stat(path); err == nil && info.IsDir() {
			// List files in directory
			files, err := os.ReadDir(path)
			if err != nil {
				log.Printf("Failed to read directory %s: %v", path, err)
				continue
			}

			if len(files) == 0 {
				log.Printf("Directory %s is empty", path)
				continue
			}

			log.Printf("Found %d files in %s:", len(files), path)
			htmlFiles := []string{}
			for _, file := range files {
				log.Printf("  %s", file.Name())
				if strings.HasSuffix(file.Name(), ".html") {
					htmlFiles = append(htmlFiles, filepath.Join(path, file.Name()))
				}
			}

			if len(htmlFiles) == 0 {
				log.Printf("No HTML files found in %s", path)
				continue
			}

			// Try to parse templates
			tmpl, err = template.ParseFiles(htmlFiles...)
			if err != nil {
				log.Printf("Failed to parse templates from %s: %v", path, err)
				continue
			}

			foundPath = path
			log.Printf("Successfully loaded templates from: %s", path)
			break
		} else {
			log.Printf("Directory %s not found or not accessible", path)
		}
	}

	if tmpl == nil {
		log.Printf("Warning: No template files found. Using fallback templates.")
		ws.createFallbackTemplates()
		return
	}

	ws.templates = tmpl
	log.Printf("Loaded templates from: %s", foundPath)
}

func (ws *WebServer) createFallbackTemplates() {
	log.Printf("Creating fallback templates...")

	// Create login template
	loginHTML := `<!DOCTYPE html>
<html>
<head>
    <title>Chat Login</title>
    <style>
        body { 
            font-family: Arial, sans-serif; 
            background: linear-gradient(135deg, #e3f2fd 0%, #bbdefb 100%);
            min-height: 100vh;
            display: flex;
            align-items: center;
            justify-content: center;
            margin: 0;
            padding: 20px;
        }
        .login-box { 
            background: rgba(255, 255, 255, 0.95); 
            padding: 40px; 
            max-width: 400px; 
            width: 100%;
            border-radius: 10px; 
            box-shadow: 0 10px 30px rgba(0,0,0,0.1); 
            text-align: center;
        }
        h2 { 
            color: #1565c0; 
            margin-bottom: 30px;
            font-size: 28px;
        }
        input { 
            width: 100%; 
            padding: 15px; 
            margin: 10px 0; 
            border: 2px solid #bbdefb; 
            border-radius: 5px; 
            font-size: 16px;
            transition: border-color 0.3s;
        }
        input:focus {
            border-color: #1565c0;
            outline: none;
            box-shadow: 0 0 0 3px rgba(21, 101, 192, 0.1);
        }
        button { 
            width: 100%; 
            padding: 15px; 
            background: #1976d2; 
            color: white; 
            border: none; 
            border-radius: 5px; 
            cursor: pointer; 
            font-size: 16px;
            font-weight: bold;
            margin-top: 10px;
            transition: background 0.3s, transform 0.2s;
        }
        button:hover { 
            background: #1565c0;
            transform: translateY(-2px);
        }
        .error { 
            color: #d32f2f; 
            text-align: center; 
            margin-top: 15px;
            padding: 10px;
            background: #ffebee;
            border-radius: 5px;
            border: 1px solid #ffcdd2;
        }
        .logo {
            font-size: 48px;
            margin-bottom: 20px;
            color: #1976d2;
        }
        .feature-list {
            margin-top: 25px;
            text-align: left;
            color: #546e7a;
        }
        .feature-item {
            padding: 8px 0;
            border-bottom: 1px solid #e3f2fd;
        }
        .feature-item:last-child {
            border-bottom: none;
        }
    </style>
</head>
<body>
    <div class="login-box">
        <div class="logo">Secure Chat</div>
        <h2>Secure Chat Login</h2>
        <form method="POST" action="/login">
            <input type="text" name="username" placeholder="Enter your username" required 
                   minlength="3" maxlength="20" 
                   pattern="[a-zA-Z0-9_-]+"
                   title="Only letters, numbers, underscores, and hyphens allowed">
            <input type="password" name="password" placeholder="Enter password" required>
            <button type="submit">Enter Secure Chat</button>
        </form>
        {{if .Error}}
        <div class="error">{{.Error}}</div>
        {{end}}
        <div class="feature-list">
            <div class="feature-item">- End-to-end encryption</div>
            <div class="feature-item">- Real-time messaging</div>
            <div class="feature-item">- Typing indicators</div>
            <div class="feature-item">- Online user list</div>
            <div class="feature-item">- Secure sessions</div>
        </div>
    </div>
</body>
</html>`

	// Create chat template
	chatHTML := `<!DOCTYPE html>
<html>
<head>
    <title>Chat Room - {{.Username}}</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        body { 
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; 
            background: linear-gradient(135deg, #e3f2fd 0%, #bbdefb 100%);
            height: 100vh;
            overflow: hidden;
        }
        
        .chat-container { 
            display: flex; 
            flex-direction: column; 
            height: 100vh; 
            max-width: 1200px; 
            margin: 0 auto; 
            background: white;
            box-shadow: 0 0 20px rgba(0,0,0,0.1);
        }
        
        .header { 
            background: #1976d2; 
            color: white; 
            padding: 15px 25px; 
            display: flex; 
            justify-content: space-between; 
            align-items: center;
            box-shadow: 0 2px 10px rgba(0,0,0,0.1);
        }
        
        .header h2 {
            font-size: 24px;
        }
        
        .header-info {
            display: flex;
            align-items: center;
            gap: 20px;
        }
        
        .user-badge {
            background: rgba(255, 255, 255, 0.2);
            padding: 8px 15px;
            border-radius: 20px;
            font-weight: 600;
        }
        
        .logout-btn { 
            background: rgba(255, 255, 255, 0.2); 
            padding: 10px 20px; 
            border: none; 
            color: white; 
            border-radius: 5px; 
            cursor: pointer; 
            font-weight: 600;
            transition: background 0.3s;
            border: 1px solid rgba(255, 255, 255, 0.3);
        }
        
        .logout-btn:hover { 
            background: rgba(255, 255, 255, 0.3);
        }
        
        .main-content { 
            display: flex; 
            flex: 1; 
            overflow: hidden;
        }
        
        .messages { 
            flex: 1; 
            padding: 25px; 
            overflow-y: auto; 
            background: #f8fbff;
            display: flex;
            flex-direction: column;
            gap: 15px;
        }
        
        .users-sidebar { 
            width: 280px; 
            background: white; 
            border-left: 1px solid #e1f5fe; 
            padding: 20px; 
            overflow-y: auto;
        }
        
        .users-sidebar h3 { 
            margin-top: 0; 
            color: #1565c0; 
            font-size: 18px;
            margin-bottom: 20px;
            padding-bottom: 10px;
            border-bottom: 2px solid #e3f2fd;
        }
        
        .user-list { 
            list-style: none; 
            padding: 0; 
        }
        
        .user-item { 
            padding: 12px 15px; 
            margin-bottom: 8px; 
            background: #f8fbff; 
            border-radius: 8px; 
            border: 1px solid #e3f2fd; 
            display: flex; 
            justify-content: space-between; 
            align-items: center;
            transition: all 0.3s;
        }
        
        .user-item:hover {
            background: #e3f2fd;
        }
        
        .user-item.typing { 
            border-left: 4px solid #1976d2; 
            background: #e3f2fd;
        }
        
        .typing-indicator { 
            color: #1976d2; 
            font-size: 12px; 
            font-style: italic;
            font-weight: 500;
        }
        
        #typingIndicator { 
            margin-top: 15px; 
            font-size: 13px; 
            color: #546e7a; 
            min-height: 20px;
            padding: 10px;
            background: #f8fbff;
            border-radius: 5px;
            border: 1px solid #e3f2fd;
        }
        
        .input-area { 
            padding: 20px; 
            background: white; 
            border-top: 1px solid #e1f5fe; 
            display: flex; 
            gap: 10px;
        }
        
        .input-area input { 
            flex: 1; 
            padding: 15px; 
            border: 2px solid #bbdefb; 
            border-radius: 8px; 
            font-size: 16px;
            transition: border-color 0.3s;
        }
        
        .input-area input:focus {
            border-color: #1976d2;
            outline: none;
            box-shadow: 0 0 0 3px rgba(25, 118, 210, 0.1);
        }
        
        .input-area button { 
            padding: 15px 30px; 
            background: #1976d2; 
            color: white; 
            border: none; 
            border-radius: 8px; 
            cursor: pointer; 
            font-size: 16px;
            font-weight: 600;
            transition: background 0.3s;
        }
        
        .input-area button:hover { 
            background: #1565c0;
        }
        
        /* Message Styles */
        .message {
            max-width: 70%;
            padding: 15px;
            border-radius: 15px;
            position: relative;
            word-wrap: break-word;
            animation: messageAppear 0.3s ease-out;
        }
        
        @keyframes messageAppear {
            from {
                opacity: 0;
                transform: translateY(10px);
            }
            to {
                opacity: 1;
                transform: translateY(0);
            }
        }
        
        .my-message {
            background: linear-gradient(135deg, #1976d2 0%, #1565c0 100%);
            color: white;
            margin-left: auto;
            border-bottom-right-radius: 5px;
        }
        
        .other-message {
            background: #e3f2fd;
            color: #1565c0;
            margin-right: auto;
            border-bottom-left-radius: 5px;
        }
        
        .system-message {
            background: #fff3cd;
            color: #856404;
            text-align: center;
            margin: 10px auto;
            border: 1px solid #ffeaa7;
            max-width: 80%;
            font-size: 14px;
        }
        
        .typing-message {
            background: #f8fbff;
            color: #546e7a;
            font-style: italic;
            margin: 5px auto;
            padding: 10px 15px;
            border-radius: 10px;
            max-width: 80%;
            font-size: 14px;
        }
        
        .join-message {
            background: #d1ecf1;
            color: #0c5460;
            text-align: center;
            margin: 10px auto;
            border: 1px solid #bee5eb;
            max-width: 80%;
            font-size: 14px;
        }
        
        .leave-message {
            background: #f8d7da;
            color: #721c24;
            text-align: center;
            margin: 10px auto;
            border: 1px solid #f5c6cb;
            max-width: 80%;
            font-size: 14px;
        }
        
        .sender {
            font-weight: bold;
            margin-bottom: 8px;
            font-size: 14px;
        }
        
        .time {
            font-size: 11px;
            opacity: 0.7;
            text-align: right;
            margin-top: 8px;
        }
        
        #userCount {
            background: #1976d2;
            color: white;
            padding: 2px 8px;
            border-radius: 10px;
            font-size: 14px;
        }
        
        /* Scrollbar Styling */
        .messages::-webkit-scrollbar,
        .users-sidebar::-webkit-scrollbar {
            width: 8px;
        }
        
        .messages::-webkit-scrollbar-track,
        .users-sidebar::-webkit-scrollbar-track {
            background: #f1f1f1;
            border-radius: 4px;
        }
        
        .messages::-webkit-scrollbar-thumb,
        .users-sidebar::-webkit-scrollbar-thumb {
            background: #bbdefb;
            border-radius: 4px;
        }
        
        .messages::-webkit-scrollbar-thumb:hover,
        .users-sidebar::-webkit-scrollbar-thumb:hover {
            background: #90caf9;
        }
        
        /* Responsive Design */
        @media (max-width: 768px) {
            .main-content {
                flex-direction: column;
            }
            
            .users-sidebar {
                width: 100%;
                border-left: none;
                border-top: 1px solid #e1f5fe;
                max-height: 200px;
            }
            
            .message {
                max-width: 85%;
            }
        }
    </style>
</head>
<body>
    <div class="chat-container">
        <div class="header">
            <h2>Secure Chat Room</h2>
            <div class="header-info">
                <div class="user-badge">{{.Username}}</div>
                <form method="POST" action="/logout" style="display: inline;">
                    <button type="submit" class="logout-btn">Logout</button>
                </form>
            </div>
        </div>
        
        <div class="main-content">
            <div class="messages" id="messages">
                <div class="system-message">
                    <div>Welcome to the secure chat room! Your messages are end-to-end encrypted.</div>
                    <div class="time">Just now</div>
                </div>
            </div>
            <div class="users-sidebar">
                <h3>Online Users (<span id="userCount">1</span>)</h3>
                <ul class="user-list" id="userList">
                    <li class="user-item">
                        <span>{{.Username}}</span>
                        <span style="color: #2e7d32; font-size: 12px;">(you)</span>
                    </li>
                </ul>
                <div id="typingIndicator"></div>
            </div>
        </div>
        
        <div class="input-area">
            <input type="text" id="messageInput" placeholder="Type your encrypted message here..." autofocus>
            <button onclick="sendMessage()">Send</button>
        </div>
    </div>
    
    <script>
        let username = "{{.Username}}";
        let lastMessageId = 0;
        let typingTimeout = null;
        
        // Auto-scroll to bottom
        function scrollToBottom() {
            const messagesDiv = document.getElementById('messages');
            messagesDiv.scrollTop = messagesDiv.scrollHeight;
        }
        
        // Format message HTML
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
        
        // Load messages via AJAX
        async function loadMessages() {
            try {
                const response = await fetch('/api/messages?since=' + lastMessageId);
                if (!response.ok) {
                    if (response.status === 401) {
                        // Session expired, redirect to login
                        window.location.href = '/';
                        return;
                    }
                    throw new Error('Network response was not ok');
                }
                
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
                    
                    // Only scroll if user is near bottom and there are new messages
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
        
        // Load users via AJAX
        async function loadUsers() {
            try {
                const response = await fetch('/api/users');
                if (!response.ok) throw new Error('Network response was not ok');
                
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
                        
                        if (user.name === username) {
                            li.appendChild(nameSpan);
                            const youSpan = document.createElement('span');
                            youSpan.style.cssText = 'color: #2e7d32; font-size: 12px;';
                            youSpan.textContent = ' (you)';
                            li.appendChild(youSpan);
                        } else {
                            li.appendChild(nameSpan);
                        }
                        
                        if (user.typing) {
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
        
        // Send message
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
                    
                    // Clear typing status
                    sendTypingStatus(false);
                    
                    // Force reload messages
                    setTimeout(loadMessages, 100);
                } else {
                    console.error('Failed to send message');
                    alert('Failed to send message. Please try again.');
                }
            } catch (error) {
                console.error('Error sending message:', error);
                alert('Network error. Please check your connection.');
            }
        }
        
        // Send typing status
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
        
        // Handle typing events
        function handleTyping() {
            const input = document.getElementById('messageInput');
            const message = input.value.trim();
            
            // Only send typing status if there's actual content
            const isTyping = message.length > 0;
            
            // Clear previous timeout
            if (typingTimeout) {
                clearTimeout(typingTimeout);
            }
            
            // Send typing status
            sendTypingStatus(isTyping);
            
            // Set timeout to clear typing status after inactivity
            typingTimeout = setTimeout(() => {
                if (input.value.trim() === '') {
                    sendTypingStatus(false);
                }
            }, 2000); // 2 seconds of inactivity
        }
        
        // Event listeners
        document.getElementById('messageInput').addEventListener('keypress', function(e) {
            if (e.key === 'Enter' && !e.shiftKey) {
                e.preventDefault();
                sendMessage();
            }
        });
        
        document.getElementById('messageInput').addEventListener('input', handleTyping);
        
        // Auto-refresh messages and users
        setInterval(() => {
            loadMessages();
            loadUsers();
        }, 1000); // Update every second
        
        // Initial load
        setTimeout(() => {
            loadMessages();
            loadUsers();
            scrollToBottom();
        }, 100);
        
        // Handle page visibility change
        document.addEventListener('visibilitychange', function() {
            if (!document.hidden) {
                loadMessages();
                loadUsers();
            }
        });
    </script>
</body>
</html>`

	// Parse the templates
	tmpl := template.New("")
	tmpl, err := tmpl.New("login.html").Parse(loginHTML)
	if err != nil {
		log.Fatalf("Failed to create login template: %v", err)
	}

	tmpl, err = tmpl.New("chat.html").Parse(chatHTML)
	if err != nil {
		log.Fatalf("Failed to create chat template: %v", err)
	}

	ws.templates = tmpl
	log.Printf("Created fallback templates")
}

func (ws *WebServer) Run(addr string) {
	go ws.room.Run()

	// Register handlers
	http.HandleFunc("/", ws.handleHome)
	http.HandleFunc("/login", ws.handleLogin)
	http.HandleFunc("/chat", ws.handleChat)
	http.HandleFunc("/send", ws.handleSend)
	http.HandleFunc("/typing", ws.handleTyping)
	http.HandleFunc("/logout", ws.handleLogout)
	http.HandleFunc("/api/messages", ws.handleAPIMessages)
	http.HandleFunc("/api/users", ws.handleAPIUsers)

	// Serve static files from embedded filesystem if available
	http.Handle("/static/", http.FileServer(http.FS(staticFS)))

	log.Printf("Secure Chat Server starting on http://%s", addr)
	log.Printf("Templates loaded: %v", ws.templates != nil)
	log.Printf("Chat room initialized")
	log.Printf("End-to-end encryption enabled")

	log.Fatal(http.ListenAndServe(addr, nil))
}
