# Video Converter

A locally hosted video converter built with Go and React. Supports YouTube video downloading and media conversion using FFmpeg and yt-dlp.

## Tech Stack

### Backend

- **Go** – Standard Library (`net/http`)
- **FFmpeg** – Video and audio processing
- **FFprobe** – Media metadata inspection
- **yt-dlp** – YouTube video and audio extraction

### Frontend

- **React** – UI library
- **TypeScript** – Static typing
- **Vite** – Development server and build tool
- **npm** – Package management

## Prerequisites

- Fedora Linux
- Go
- Node.js
- npm

## Installation

### 1. Install Dependencies

```bash
sudo dnf install golang nodejs npm
```

### 2. Verify Installation

```bash
go version && node --version && npm --version
```

### 3. Clone the Repository

```bash
git clone [repository-url]
cd video-converter
```

## Project Setup

### Backend

```bash
cd backend
go mod init video-converter
go run .
```

The Go server runs at:

`http://localhost:8080`

### Frontend

Open another terminal:

```bash
cd frontend
npm install
npm run dev
```

The Vite development server runs at:

`http://localhost:5173`

## Development

Run the backend and frontend independently during development.

| Service        | Address                 |
| -------------- | ----------------------- |
| Go Backend     | `http://localhost:8080` |
| React Frontend | `http://localhost:5173` |

## Core Components

| Component | Responsibility                     |
| --------- | ---------------------------------- |
| Go        | Backend API and process management |
| React     | User interface                     |
| yt-dlp    | YouTube extraction and downloading |
| FFmpeg    | Media conversion and processing    |
| FFprobe   | Media inspection                   |

## License

[Specify license]
