# Cars Viewer

## Project Overview
Cars Viewer is a web application that showcases information about different car models, their specifications, and manufacturers. It acts as a Backend-For-Frontend (BFF), utilizing a Go backend to communicate with a local Node.js Cars API, and serves a dynamic responsive HTML+Javascript frontend.

The project demonstrates API integration, asynchronous event handling using Go routines and channels, backend state management, and frontend DOM manipulation.

## Features

### Core Functionality
* **Dynamic Display:** Fetches and displays cars, manufacturers, and categories in a responsive CSS grid.
* **Detailed View:** Clicking a car opens a side panel displaying indepth engine specifications and manufacturer history.
* **Image Serving:** The Go server acts as a static file server to route and display car images.
* **Asynchronous Event Tracking:** Every user click is sent to the Go backend and processed asynchronously using _Goroutines and Channels_ to prevent blocking the main thread.
* **Error Handling:** Custom, user-friendly HTML pages for `404 Not Found` and `500 Internal Server Error`.

### Bonus / Extra Functionality Implemented
1. **Personalized Recommendations (Backend State):** 
   * The Go server tracks user clicks in memory using a `sync.Mutex` to prevent race conditions.
   * It calculates the user's favorite car category and dynamically serves a "Recommended for You" section.
2. **Advanced Filtering:** 
   * A frontend dropdown allows users to filter the car grid by category (e.g., SUV, Sedan, Truck) without reloading the page.
3. **Side-by-Side Comparisons:** 
   * Users can select two cars using the "+ Compare" button to trigger a modal showing a direct, side by side table comparison of their specifications.

---

## Setup and Installation

### Prerequisites
* **Go** (v1.26 or higher recommended)
* **Node.js** and **npm** (for the provided Cars API)


### Cloning the Repository

```sh
git clone https://gitea.kood.tech/muhammadowaisjaved/viewer.git
cd viewer
```

### Step 1: Start the Node.js API

The Go backend relies on the local Node.js API for raw data.

1. Open a terminal and navigate to the `api` folder inside our project repo `viewer`:
```bash
   cd api
```
2.  Install the dependencies:
```sh
npm install
make build
```
3. Start the API server:
```sh 
make run
```
_(Ensure it is running on port 3000, or update the NodeAPIURL in lib/api.go if it differs)._

### Step 2: Start the Go Backend

1. Open a new terminal window and navigate to the root project folder `viewer`.

2. Initialize the Go module (if you haven't already):
```sh
go mod init viewer
```

3. Run the Go server:
```sh
go run main.go
```

The server will start on http://localhost:8080.

--- 
## Usage Guide
1. **View Cars:** Open your web browser and navigate to http://localhost:8080.

2. **Filter:** Use the dropdown menu at the sidebar to filter cars by category or Advance filter.
3. **View Details:** Click on a car card to slide open the details panel. This will also trigger an asynchronous event in the Go backend.
4. **Get Recommendations:** Click on a few cars of the same category (e.g., 3 different Sedans ), close the panel, and watch the **"Recommended for You"** section appear at the bottom!
5. **Compare Cars:** Click the "+ Compare" button on any two cars to open the comparison modal

