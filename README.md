# Project Description

This repositiory demonstrates how to create a simple TCP based protocol using a type-length-value (TLV) approach.

# Features & How it works

- A TCP server that listens and accepts connections from TCP clients on port **8090**
- A TCP client that sends "Hello world, this is a binary" to the TCP server. 

**NB**: The TCP client and server must run as separate processes. The TCP client will be modified at a later stage to allow different types of messages to be sent.

# Usage

```bash
git clone <repo_url>
cd <project_folder>
go build -o tcp-run main.go
```

### Running the TCP server
```bash
./tcp-run server
```

### Running the TCP client
```bash
./tcp-run client
```
# Project Status

Currently incomplete but I would say it is about 50% done