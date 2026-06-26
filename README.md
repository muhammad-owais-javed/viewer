# Car Viewer
## Project Overview
This project includes a fully featured Web Interface created via Go HTTP server for serving website, which showcases information about different car models, their specifications, manufacturers, and more.

## Features

### Web Interface
* **Built-in HTTP Server:** A lightweight Go server serving HTML templates and static assets.
* **UI:** A modern, light themed interface styled with custom CSS (`style.css`).
* **HTTP Compliance:** 
  * `GET /` returns `200 OK`.

---

## Project Structure

```text
.
├── main.go                   # Entry point, CLI routing, and server initialization
├── lib/                      # Core library packages
│   ├── api.go                # API parsing 
│   └── types.go              # Types classification
├── templates/                
│   └── index.html            # HTML template for the website
├── static/                   
│   └── style.css             # Custom CSS styling for the website   
└── README.md                 # This documentation file
```

## Setup and Installation Instructions

### Prerequisites
* [Go](https://golang.org/doc/install ) (version 1.18 or higher).
* Git (for cloning the repository)

### Cloning the Repository
```sh
git clone https://gitea.kood.tech/muhammadowaisjaved/viewer.git
cd viewer
```
## Usage Guidegit b
