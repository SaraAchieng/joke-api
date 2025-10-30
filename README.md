# 🧰 Prompt-Powered Kickstart: Building a Beginner’s Toolkit for Go (Golang)

## 🎯 Project Overview

This project — **Joke API** — was built as part of the **Moringa AI Capstone Project** to explore and learn the Go programming language using AI prompts.  
The goal was to create a **simple RESTful API** that allows users to view, retrieve random, and add new jokes — all managed in a local JSON file.  

The project demonstrates:
- Learning Go through Generative AI prompts.
- Building a minimal API with file-based persistence.
- Using VS Code, REST Client, and cURL for testing.

---

## ⚙️ Objective

To build a **beginner-friendly toolkit** that helps anyone learn Go by creating a small but functional API project in a single day.  
By following this guide, a learner can:
- Set up Go on their local machine.
- Build and run a simple web server.
- Create and interact with API endpoints.
- Use JSON files for lightweight data storage.

---

## 🧠 What is Go (Golang)?

**Go** is a modern, statically typed programming language created by Google.  
It’s known for:
- High performance and fast compilation.
- Easy concurrency (via goroutines).
- Clean and minimal syntax.
- Scalability for APIs, microservices, and cloud systems.

💡 **Real-world example:**  
Go powers popular systems like **Docker**, **Kubernetes**, and **Terraform**.

---

## 🧩 Tech Stack

| Component | Description |
|------------|--------------|
| **Language** | Go (Golang) |
| **Framework** | Standard Go `net/http` package |
| **Data Storage** | `jokes.json` file |
| **Tools** | VS Code, REST Client Extension, cURL |
| **AI Assistant** | Moringa GenAI Platform (ai.moringaschool.com) |

---

## 🗂️ Project Structure

```
joke-api/
│
├── main.go               # Main application entry point
├── jokes.json            # Stores jokes data
├── joke-api-test.http    # API test requests (VS Code REST Client)
├── go.mod                # Go module dependencies
└── README.md             # Project documentation
```

---

## 💻 Setup & Installation

### 1. Install Go
Download and install Go from the official site:  
👉 [https://go.dev/dl/](https://go.dev/dl/)

After installation, verify with:
```bash
go version
```

### 2. Clone or Create the Project
```bash
git clone https://github.com/<your-username>/joke-api.git
cd joke-api
```

### 3. Initialize the Go Module
```bash
go mod init joke-api
go mod tidy
```

### 4. Run the Server
```bash
go run main.go
```

Your API should now be running at:
```
http://localhost:8080
```

---

## 🧪 Testing the API

### Option 1: Using VS Code REST Client
Install the REST Client extension, open `joke-api-test.http`, and click **Send Request** above any endpoint.

### Option 2: Using cURL

#### ➕ Add a new joke
```bash
curl -X POST http://localhost:8080/jokes -H "Content-Type: application/json" -d "{\"text\":\"Why did the Go developer quit his job? He didn’t get a raise (goroutines).\"}"
```

#### 📜 Get all jokes
```bash
curl http://localhost:8080/jokes
```

#### 🎲 Get a random joke
```bash
curl http://localhost:8080/jokes/random
```

---

## ⚠️ Common Issues & Fixes

| Issue | Cause | Fix |
|-------|--------|-----|
| `'jq' is not recognized` | `jq` not installed | Install using `winget install jqlang.jq` or test with VS Code REST Client |
| `Error reading jokes.json` | File missing or empty | The app auto-creates it on first run |
| Port already in use | Another app using `8080` | Change port in `main.go` (e.g., `:8081`) |

---

## 🧵 Example Output

### ✅ Get All Jokes
```json
[
  {
    "id": 1,
    "text": "Why do programmers prefer dark mode? Because light attracts bugs."
  },
  {
    "id": 2,
    "text": "How many programmers does it take to change a light bulb? None. It’s a hardware problem."
  }
]
```

---

## 🪄 Reflection: AI Prompt Journal

During development, several AI prompts were used via **ai.moringaschool.com** to:
- Scaffold the project structure.
- Generate Go code templates.
- Debug file handling issues.
- Refine JSON serialization and server logic.

### 💬 Example Prompts
- *"Generate a minimal Go REST API that reads and writes jokes from a JSON file."*  
- *"Fix file handling issues in Go when writing JSON."*  
- *"How to test a Go API using VS Code REST Client?"*

---

## 📚 References

- [Official Go Documentation](https://go.dev/doc/)
- [Go by Example](https://gobyexample.com/)
- [Moringa GenAI Platform](https://ai.moringaschool.com)
- [VS Code REST Client Extension](https://marketplace.visualstudio.com/items?itemName=humao.rest-client)

---

## ✨ Author
**Sara Achieng Otieno**  
[GitHub](https://github.com/SaraAchieng) | [LinkedIn](https://linkedin.com/in/sara-achieng)

---

## 🏁 Conclusion

This **Joke API** project demonstrates how beginners can learn Go quickly using **prompt engineering and hands-on experimentation**.  
With AI-assisted guidance, it’s possible to build, document, and test a working REST API — all in a single day!
