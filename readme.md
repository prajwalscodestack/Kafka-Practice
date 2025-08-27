# Kafka Practice Project

This project is a hands-on exploration of core Apache Kafka concepts—**Producers**, **Consumers**, **Brokers**, and **Topics**—using the **`kafka-go`** library. It features a simple, real-time application that simulates a user registration system to illustrate a complete data flow from a web form to a live, updating frontend.

---

### 🚀 Getting Started

To run this project locally, you will need **Go** and **Docker** installed on your machine.

#### Prerequisites

* **Go 1.24.6**: The backend is written in Go.
* **Docker & Docker Compose**: Used for setting up a local Kafka cluster.

#### Running the Application

1.  **Start the Kafka Cluster**:
    Navigate to the root directory within the project and run the command to start the Kafka and Zookeeper containers:
    ```bash
    docker-compose up -d
    ```

2.  **Run the Go Backend**:
    From the project's root directory, navigate to useringest folder and run
    ```bash
    go run main.go
    ```
    Open Another terminal and navigate to useranalytic folder and run
    ```bash
    go run main.go
    ```

3.  **Run the Frontend**:
    From the project's root directory, navigate to real-time-dashboard folder and run
    ```bash
    npm install
    npm run dev
    ```
    Use node v22.8.0

---

### 💡 How It Works

The project models a modern event-driven architecture to provide a clear example of Kafka's role.

1.  **Producer**: When you submit the registration form, the Go backend(useringest) acts as a **Producer**. It serializes the user's data and publishes it as a message to a Kafka topic.

2.  **Consumer**: Simultaneously, a separate part of the Go backend(useranalytic) operates as a **Consumer**. It subscribes to the same topic, waiting for new messages to arrive.

3.  **Broker & Topic**: The **Kafka Broker** is the heart of the system. It receives messages from the producer and stores them durably within the specified **Topic**, making them available for the consumer to read.

4.  **WebSockets**: As soon as the consumer receives a new registration message from Kafka, it uses a **WebSocket** connection to push the data directly to the connected frontend. This ensures that the frontend updates in real-time without needing to refresh the page.

---