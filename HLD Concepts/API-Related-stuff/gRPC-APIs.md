# gRPC API

### What is gRPC?
gRPC stands for Google Remote Procedure Call. It is a high-performance RPC (Remote Procedure Call) framework developed by Google. It's primarily used for client-server communication.

### Features of gRPC:
- Cross-Platform Support: gRPC supports multiple languages, such as Go, Java, C++, Python, etc.
- HTTP/2 Based: It uses the HTTP/2 protocol, which offers features like multiplexing, flow control, header compression, and bi-directional streaming.
- Protocol Buffers (Protobuf): gRPC uses Protocol Buffers for data serialization, which is fast and efficient.
- Streaming: gRPC supports full-duplex streaming, allowing both client and server to send and receive data simultaneously.

### gRPC vs REST
- **Performance:** gRPC is generally faster than REST due to its use of HTTP/2 and Protocol Buffers.
- **Complexity:** gRPC is more complex than REST, especially for developers who are new to gRPC.
- **Scalability:** gRPC is designed for high-traffic and high-performance applications, making it a better choice for large-scale systems.

### gRPC in Go
To use gRPC in Go, you'll need to install the `google.golang.org/grpc` package. You can then define your service using Protocol Buffers and generate the necessary code using the `protoc` compiler.


### How gRPC Works:
1. Service Definition:  
First, you define your service in a Protobuf file (.proto). This file describes the methods of the service and the structure of the request and response.
```
syntax = "proto3";

service TransactionService {
    rpc AddTransaction (Transaction) returns (Response);
    rpc GetTransaction (TransactionId) returns (Transaction);
    rpc GetSum (TransactionId) returns (SumResponse);
}

message Transaction {
    int64 id = 1;
    double amount = 2;
    int64 parent_id = 3;
    string type = 4;
}

message TransactionId {
    int64 id = 1;
}

message Response {
    string status = 1;
}

message SumResponse {
    double sum = 1;
}
```
2. Code Generation:  
Use the Protobuf compiler (protoc) to generate code from the .proto file. This code will be used by both the client and the server.
```
protoc --go_out=. --go-grpc_out=. transaction.proto
```
3. Implementing the Server:  
On the server side, you implement the methods defined in the .proto file.
```
type server struct {
    TransactionServiceUnimplementedServer
}

func (s *server) AddTransaction(ctx context.Context, req *Transaction) (*Response, error) {
    // Implement logic here
    return &Response{Status: "ok"}, nil
}
```
4. Implementing the Client:  
On the client side, you use the gRPC stub to call the server's methods.
```
conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
if err != nil {
    log.Fatalf("did not connect: %v", err)
}
defer conn.Close()
client := NewTransactionServiceClient(conn)

res, err := client.AddTransaction(context.Background(), &Transaction{Id: 1, Amount: 100.0})
if err != nil {
    log.Fatalf("could not add transaction: %v", err)
}
log.Printf("Transaction added: %s", res.Status)
```
5. Running the Server and Client:  
- Run the server, which listens on a specified port and processes requests from the client.
- The client sends requests to the service and receives responses.

### Why Use gRPC?
- Efficiency: Protobuf is lightweight and fast, making gRPC ideal for high-performance services.
- Streaming Support: gRPC allows bi-directional streaming, useful in complex real-time communication scenarios.
- Strong Typing: Protobuf provides strong typing, helping to catch errors at compile-time rather than runtime.
- Interoperability: gRPC supports multiple programming languages, making it a versatile choice for cross-language communication.
- It’s ideal for real-time communication applications, such as chat apps, live data feeds, etc.
- gRPC is also widely used in cloud-based services and APIs requiring high throughput and low latency.

### Difference between web Socket and gRPC connections
Both WebSockets and gRPC support bidirectional communication, but they serve different purposes and have distinct characteristics:
1. WebSockets:
- Purpose: WebSockets are designed for real-time, full-duplex communication over a single, long-lived TCP connection. This makes them ideal for applications that require continuous, interactive data exchange, like chat applications or live updates.
- Protocol: They start with an HTTP/1.1 handshake to establish the connection, and once established, switch to the WebSocket protocol for communication.
- Communication Style: WebSockets support bidirectional messaging, allowing both the client and server to send messages at any time. The connection remains open as long as needed.
- Data Format: Messages can be sent as text or binary data. While flexible, it often requires additional handling for structured data, such as using JSON.
- Use Cases: Best suited for real-time interactions, such as live sports updates, online gaming, and continuous data streams.
- Complexity: While simple to implement for real-time messaging, it requires handling reconnections, scaling, and state management.

2. gRPC:
- Purpose: gRPC is designed for efficient, high-performance communication between services, especially in a microservices architecture. It facilitates Remote Procedure Calls (RPCs), allowing clients to call methods on servers as if they were local.
- Protocol: It uses HTTP/2, which offers advanced features like multiplexing, flow control, and header compression for better performance compared to HTTP/1.1.
- Communication Style: gRPC supports not just unary (single request/response) but also streaming methods, allowing for bidirectional streaming where both the client and server can send a continuous stream of messages.
- Data Format: It uses Protocol Buffers (Protobuf) for serialization, which is highly efficient and compact, making it suitable for scenarios where performance and data size are critical.
- Use Cases: Ideal for **service-to-service** communication in microservices, high-performance APIs, and real-time data processing with complex data structures.
- Complexity: It requires defining service contracts with Protobuf, generating client and server code, and handling more complex scenarios like streaming. However, it provides built-in support for features like authentication, load balancing, and error handling.
