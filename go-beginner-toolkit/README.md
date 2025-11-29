# Go Hello Server - Beginner's Project

A simple concurrent web server built with Go that demonstrates basic HTTP handling, routing, and goroutines.

## 🚀 Features

- Multiple HTTP routes (/, /hello, /about)
- Request counting with thread-safe operations
- Concurrent request handling using goroutines
- Personalized greetings with query parameters
- Timestamps and server statistics

## 📋 Prerequisites

- Go 1.20 or higher
- A terminal/command prompt
- A web browser or curl for testing

## 🔧 Installation

1. **Clone or download this project**:
```bash
git clone <your-repo-url>
cd hello-server
```

2. **Verify Go installation**:
```bash
go version
```
You should see something like: `go version go1.21.5 linux/amd64`

3. **Initialize Go modules** (if not already done):
```bash
go mod init hello-server
```

## 🏃 Running the Server

### Option 1: Run directly with Go
```bash
go run main.go
```

### Option 2: Build and run executable
```bash
# Build the executable
go build -o server main.go

# Run it
./server
```

### Option 3: Build for different platforms
```bash
# For Windows
GOOS=windows GOARCH=amd64 go build -o server.exe main.go

# For Linux
GOOS=linux GOARCH=amd64 go build -o server-linux main.go

# For macOS
GOOS=darwin GOARCH=amd64 go build -o server-mac main.go
```

## 🌐 Testing the Server

Once the server is running, you'll see:
```
🌐 Server starting on http://localhost:8080
Press Ctrl+C to stop the server
```

### Test with a browser:
Open your browser and visit:
- `http://localhost:8080` - Home page with statistics
- `http://localhost:8080/hello` - Generic greeting
- `http://localhost:8080/hello?name=YourName` - Personalized greeting
- `http://localhost:8080/about` - About page

### Test with curl:
```bash
# Home page
curl http://localhost:8080

# Hello with name parameter
curl http://localhost:8080/hello?name=Alice

# About page
curl http://localhost:8080/about
```

## 📁 Project Structure

```
hello-server/
│
├── main.go           # Main server code
├── go.mod           # Go module definition
├── README.md        # This file
└── server           # Compiled executable (after build)
```

## 🎯 Learning Objectives

This project demonstrates:
1. **HTTP Server Creation**: Using Go's `net/http` package
2. **Routing**: Handling multiple endpoints
3. **Concurrency**: Using goroutines for concurrent operations
4. **Thread Safety**: Using mutex for safe counter access
5. **Query Parameters**: Extracting URL parameters
6. **Error Handling**: Basic error handling patterns

## 🐛 Troubleshooting

### Port Already in Use
If you see `address already in use`, another application is using port 8080:
```bash
# Find the process using port 8080
lsof -i :8080

# Kill it (replace PID with actual process ID)
kill -9 <PID>

# Or change the port in main.go
port := ":8081"
```

### Go Command Not Found
Add Go to your PATH:
```bash
export PATH=$PATH:/usr/local/go/bin
```

### Module Errors
Initialize the Go module:
```bash
go mod init hello-server
```

## 📚 Next Steps

After mastering this basic server, try:
1. Adding a JSON API endpoint
2. Implementing POST request handling
3. Connecting to a database
4. Adding middleware for logging
5. Creating unit tests
6. Adding HTML templates

## 📖 Resources

- [Official Go Documentation](https://go.dev/doc/)
- [A Tour of Go](https://go.dev/tour/)
- [Go by Example](https://gobyexample.com/)
- [Effective Go](https://go.dev/doc/effective_go)

## 📝 License

MIT License - Feel free to use this code for learning purposes.

## 🤝 Contributing

This is a beginner's learning project. Feel free to fork and experiment!

## ✨ Acknowledgments

Created as part of the Moringa AI Capstone Project - Beginner's Toolkit with GenAI.

---

**Happy Coding! 🎉**