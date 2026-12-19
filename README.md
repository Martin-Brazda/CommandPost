# CommandPost

CommandPost is an API development environment and CLI generator built with Wails (Go) and React (TypeScript). It provides an interface for interacting with APIs and generating corresponding standalone CLI tools in Go.

---

## Key Features

### API Workspace
- **OpenAPI 3.0 Support**: Parse and load specifications via remote URL or local file (`JSON/YAML`).
- **Request Builder**: Construct HTTP requests (GET, POST, PUT, DELETE, PATCH) with configurable Query Parameters, Headers, and Request Bodies (Raw, Form-Data, URLEncoded).
- **Authentication**: Native support for Bearer Tokens, Basic Auth, OAuth2 flows, and API Keys (Header/Query injection).
- **UI Design**: Custom dark-mode interface with resizable components.

### CLI Generation
- **Command Preview**: Real-time preview of the equivalent CLI command based on current request parameters.
- **Cobra Integration**: Scaffolds standalone Go source code utilizing the `spf13/cobra` library directly from the OpenAPI specification.
- **Code Structure**: Commands are grouped according to OpenAPI tags and include request validation, bash completion hooks, and environment variable configuration flags.

### Data Persistence
- **Local Storage**: All requests and responses are saved to a local SQLite database configured in WAL mode.
- **Postman Compatibility**: Import Postman collections, including nested folder structures and request data.
- **Request History**: Re-execute previous requests from the persistent history log or saved collections.

### Environment Configuration
- **Context Switching**: Define and switch between environments (e.g., Development, Staging, Production) with distinct Base URLs and key-value variables.
- **Variable Interpolation**: Support for `{{variable}}` syntax in URLs, headers, and request bodies for environment-specific execution.

---

## Technical Stack

| Component | Technologies |
| :--- | :--- |
| **Desktop Framework** | [Wails v2](https://wails.io/) |
| **Backend Runtime** | Go 1.24+, SQLite (`modernc.org/sqlite`) |
| **Frontend Runtime** | React 18, TypeScript, Vite |
| **Styling & Assets** | Custom CSS, Lucide React Icons |

---

## Getting Started

### Prerequisites
- [Go](https://golang.org/doc/install) (1.24+)
- [Node.js](https://nodejs.org/) & [npm](https://www.npmjs.com/)
- [Wails CLI](https://wails.io/docs/gettingstarted/installation)

### Installation & Compilation

1. **Clone the repository:**
   ```bash
   git clone https://github.com/3-x-9/CommandPost.git
   cd CommandPost
   ```

2. **Development Mode:**
   ```bash
   wails dev
   ```
   *Compiles the Go backend and starts the Vite development server with hot-module reloading.*

3. **Production Build:**
   ```bash
   wails build
   ```
   *Outputs the compiled, standalone OS-specific binary to the `build/bin` directory.*

---

## Architecture Overview

- **Concurrency Management**: To mitigate SQLite `database is locked` errors during concurrent operations, database mutations are sent to a centralized Go channel (`dbChan`) and executed sequentially by a background worker goroutine.
- **Database Configuration**: SQLite operates in Write-Ahead Logging (WAL) mode, permitting concurrent read operations while the worker executes writes.
- **Frontend-Backend IPC**: Leverages the Wails IPC bridge for native OS dialogs (file/directory selection) and executing HTTP requests via the Go standard library (`net/http`) to bypass browser CORS restrictions.

---

## License
This project is licensed under the MIT License.
