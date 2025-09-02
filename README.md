# Bank Vulnerability Model

An educational project to demonstrate a logical vulnerability in a simplified bank transaction system. This project consists of a backend API built with Node.js and TypeScript, and an API testing suite written in Go.

The goal is to show how a bug in transaction handling can lead to fund duplication. You'll use a local REST server to simulate the bug and Go tests to automatically reproduce the scenario.

---

## Prerequisites

Before you begin, make sure you have the following software installed on your system:

- **Node.js & npm:** [Download and install from the official website](https://nodejs.org/en/download/)
- **Go:** [Download and install the latest version](https://go.dev/doc/install)
- **Git:** [Download and install Git](https://git-scm.com/downloads)

---

## Getting Started

Follow these steps to set up the project locally.

### 1. Clone the Repository

Open your terminal or command prompt and run the following command to clone the project:

git clone git@github.com:Andrey-Roshchupkin/one-million-bug-go-backend-testing.git
one-million-bug-go-backend-testing

### 2. Install Server Dependencies

The backend server is located in the server/ directory. You need to install all its required packages.

cd server
npm install

### 3. Start the Server

Once the dependencies are installed, you can start the server. This command will launch the server and automatically restart it whenever you make changes to the code.

npm run dev

_**Note:** This project uses ts-node-devfor live reloading. If you prefer a simple run, you can usenpx ts-node server.ts._

The server will start on port 3000. You can now access the interactive API documentation (Swagger) at:

http://localhost:3000/api-docs

---

## Project Structure

- **server/**: The core of the backend application (Node.js/TypeScript).
  *apiRoutes.ts: Defines all REST API endpoints and their logic.
  *databaseService.ts: Handles database initialization and connection.
  *server.ts: The main Express server file.
  *swagger.ts: Configures the API documentation.
- **go-tests/**: Contains the API testing suite built with Go.
- **README.md**: This file.
- **Makefile**: A utility for automating common tasks (e.g., running tests, cleaning up).

---

## API Documentation

The API is fully documented using Swagger. Once the server is running, open a web browser and navigate to [http://localhost:3000/api-docs](http://localhost:3000/api-docs) to view all available endpoints and interact with them directly.

This documentation will be essential for manually reproducing the bug.

---

## Next Steps

After the server is running, you can either:

- **Manually reproduce the bug** by making requests to the API.
- **Run the automated Go tests** to see the vulnerability in action. You can find instructions for running the tests in the go-tests/directory'sREADME.mdor by using theMakefile command.

---

_**Disclaimer:** This is a simplified model for educational purposes only. Do not use this code in a production environment._
