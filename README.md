# Mailclimp 🚀

A concurrent bulk email sender built using **Go (Golang)**. This project demonstrates how to efficiently process and send emails to multiple recipients using Goroutines, Channels, and the Worker Pool pattern.

## ✨ Features

- **Concurrent Processing:** Uses multiple Goroutines to process emails simultaneously.
- **Worker Pool:** Distributes email-sending tasks among multiple workers.
- **CSV Integration:** Reads recipient names and email addresses from a CSV file.
- **Email Templates:** Uses templates to generate personalized email content.
- **SMTP Integration:** Sends emails using Go's built-in SMTP package.
- **Channel Communication:** Uses Go Channels to distribute tasks between producers and consumers.
- **Synchronization:** Uses `sync.WaitGroup` to coordinate worker execution.
- **Local Email Testing:** Integrates with Mailpit to test email delivery locally.

## 🛠️ Tech Stack

| Technology | Purpose |
|---|---|
| Go | Backend programming |
| Goroutines | Concurrent execution |
| Channels | Communication between Goroutines |
| WaitGroup | Goroutine synchronization |
| SMTP | Email sending |
| CSV | Recipient data management |
| HTML Templates | Email content generation |
| Docker | Running Mailpit |
| Mailpit | Local email testing |

## 📁 Project Structure

```text
Mailclimp/
│
├── main.go          # Application entry point
├── producer.go      # Reads recipients from CSV
├── consumer.go      # Worker pool for sending emails
├── emails.csv       # Recipient data
├── email.tmpl       # Email template
├── go.mod           # Go module configuration
└── README.md        # Project documentation
```

## ⚙️ Installation & Setup

### 1. Clone the repository

```bash
git clone https://github.com/AkshayPangarkar/Mailclimp.git
cd Mailclimp
```

### 2. Start Mailpit using Docker

```bash
docker run -d \
  --restart unless-stopped \
  --name mailpit \
  -p 8025:8025 \
  -p 1025:1025 \
  axllent/mailpit
```

### 3. Install dependencies

```bash
go mod tidy
```

### 4. Run the application

```bash
go run .
```

### 5. View sent emails

Open the following URL in your browser:

http://localhost:8025

Mailpit provides a local email testing interface where you can inspect emails sent by your application.

## 🔄 How It Works

1. **Producer:** Reads recipient information from the CSV file.
2. **Channel:** Passes recipient data to the workers.
3. **Workers:** Multiple Goroutines receive recipients and process email-sending tasks.
4. **Template:** Generates personalized email content.
5. **SMTP:** Sends emails to the local Mailpit SMTP server.
6. **WaitGroup:** Ensures all workers complete their tasks.

## 🎯 Learning Objectives

This project helped me understand:

- Go Concurrency and Parallelism
- Goroutines and Channels
- Worker Pool Architecture
- CSV File Handling
- SMTP Communication
- HTML Email Templates
- Synchronization using WaitGroup

## 👨‍💻 Author

**Akshay Pangarkar**

- GitHub: [@AkshayPangarkar](https://github.com/AkshayPangarkar)

---

⭐ If you find this project useful, consider giving it a star!