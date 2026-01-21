# Vexis Linux Daemon API

## Connection

The daemon listens on a Unix socket (or Named Pipe on Windows):
- Linux/macOS: `/tmp/vexis.sock`
- Windows: `\\.\pipe\vexis`

## Protocol

JSON-RPC over the socket connection.

## Methods

### lab.list
Lists all labs.

**Request:**
```json
{"method": "lab.list"}
```

**Response:**
```json
{"result": [{"id": "lab-123", "name": "kali", "status": "running"}]}
```

### lab.start
Starts a lab.

**Request:**
```json
{"method": "lab.start", "params": {"id": "lab-123"}}
```

### lab.stop
Stops a lab.

**Request:**
```json
{"method": "lab.stop", "params": {"id": "lab-123"}}
```

### distros.list
Lists available WSL distributions.

**Request:**
```json
{"method": "distros.list"}
```
