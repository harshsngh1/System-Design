# Network Protocols

- Application Layer of OSI model has two type of protocols:
    - Request-Response protocols(client server)
        - HTTP
        - FTP
        - SMTP
        - web sockets
    - Connection-Oriented protocols(peer-peer)
        - WebRTC

## HTTP protocol
- It operates at the application layer of the OSI model.
- HTTP is a request-response protocol.
- Each request-response pair is independent; the server does not retain information about previous requests.
- HTTP is a stateless protocol.
- HTTP is a connectionless protocol.
- HTTP is a text-based protocol.
> Key Components in HLD:
- Client: Initiates requests to the server (e.g., browsers, mobile apps, IoT devices).
- Server: Responds to client requests, serving web pages, APIs, or other resources.
- Security: Implement HTTPS, CORS, OAuth, JWT for secure data transfer and access control.
- Caching: Use caching mechanisms like Redis, Memcached to reduce server load and improve performance.
- Load Balancing: Distribute incoming traffic across multiple servers to ensure scalability and reliability.
- Content Delivery Network (CDN): Store and serve static resources from edge servers to reduce latency and improve user experience.
- API Gateway: Acts as an entry point for API requests, handling authentication, rate limiting, and request routing.
- Database: Store and manage data, using relational databases like MySQL, PostgreSQL, or NoSQL databases like MongoDB, Cassandra.

> HTTP Methods:
- GET: Retrieve a resource.
- POST: Create a new resource.
- PUT: Update an existing resource.
- DELETE: Delete a resource.
- HEAD: Retrieve metadata about a resource.
- OPTIONS: Describe the communication options for a resource.
- PATCH: Partially update an existing resource.

## Web Socket
- It operates at the application layer of the OSI model.
-  WebSocket provides a full-duplex communication channel over a single, long-lived TCP connection, enabling real-time interaction between client and server.
- WebSocket is a bi-directional protocol, allowing both the client and server to send data at any time.
- WebSocket is a connection-oriented protocol.
> Key Components in HLD:
- Client: Establishes a WebSocket connection to the server (e.g., web browsers, mobile apps)
- Server: Handles WebSocket connections, sending and receiving messages in real-time.
- Security: Implement WebSocket over TLS (wss) for secure data transfer.
- Connection Management: Handle connection establishment, closure, and reconnection.
- Message Handling: Process incoming messages, handling different message types and formats.
- Broadcasting: Send messages to multiple clients connected to the server.
- Authentication and Authorization: Implement authentication and authorization mechanisms to control access to WebSocket connections.
> WebSocket Message Types:
- Text messages: Contain human-readable text.
- Binary messages: Contain binary data.
- Ping and Pong messages: Used for keep-alive and heartbeat mechanisms.
> WebSocket Connection States:
- Connecting: The client is establishing a connection to the server.
- Open: The connection is established, and data can be exchanged.
- Closing: The client or server is closing the connection.
- Closed: The connection is closed, and no further data can be exchanged.
> Handshake Process:
1. Client initiates a WebSocket connection by sending a WebSocket handshake request to the server. The client sends an HTTP request with an Upgrade header to switch the protocol to WebSocket.
2. Server responds with a WebSocket handshake response, including the WebSocket protocol version and a unique connection ID. The server responds with an HTTP 101 status code to indicate the protocol switch.
3. Client and server establish a WebSocket connection, enabling bi-directional communication.

> Scaling WebSocket Connections:

Load Balancing:

- Sticky Sessions: Also known as session affinity, sticky sessions ensure that all requests from a particular client are sent to the same server. This is crucial for WebSocket because it is a stateful connection, meaning the server maintains the state of the connection.
Example:
- A load balancer can be configured to use sticky sessions based on client IP or a session cookie.
Popular load balancers like Nginx, HAProxy, and AWS Elastic Load Balancer support sticky sessions.

> Handling Abrupt WebSocket Connection Breaks
1. Detection:
- Implement a heartbeat mechanism where the client and server periodically send ping/pong frames to each other.
- If the server does not receive a heartbeat within a specified time, it can assume the connection is broken.
2. Reconnection:
- Implement a reconnection logic on the client side.
- Use exponential backoff to avoid overwhelming the server with reconnection attempts.
- Persist session data on the client so that it can resume the session state after reconnection.
3. Session Persistence:
- Store session data on the server-side, so that when the client reconnects, the server can
restore the session state.
4. Connection Pooling:
- Implement a connection pool to manage WebSocket connections.
- This allows the server to reuse existing connections, reducing the overhead of creating new connections.


> Use Cases:
- Real-time updates: Use WebSocket for live updates, such as stock prices, sports scores, or
live chat applications.
- Live streaming: Use WebSocket for live video or audio streaming, such as video conferencing or live
broadcasting.
- Collaborative editing: Use WebSocket for collaborative editing, such as Google Docs or real-time
collaboration tools.
- Gaming: Use WebSocket for real-time communication in online games, such as multiplayer games or
real-time strategy games.

## WebRTC (Web Real-Time Communication)
- WebRTC is a collection of protocols and APIs that enable real-time peer-to-peer audio, video, and data communication directly between browsers without the need for plugins.
- WebRTC is built on top of several technologies, including:
- PeerConnection: Establishes a peer-to-peer connection between two browsers.
- DataChannel: Enables peer-to-peer data transfer between browsers.
- MediaStream: Represents a stream of audio or video media.
- Uses UDP protocol and is one of the reason it is fast.
> Key Components:
- PeerConnection: Manages the connection to another WebRTC device and handles the media streams.
- MediaStream: Represents the streams of media content (audio and video) to be sent or received.
- RTCDataChannel: Allows peer-to-peer data exchange for text, files, or arbitrary data.
> Key Protocols:
- ICE (Interactive Connectivity Establishment): Helps WebRTC to find the best path to connect peers by traversing NAT and firewalls.
- DTLS-SRTP (Datagram Transport Layer Security-Secure Real-time Transport Protocol): Provides
encryption and authentication for WebRTC media streams.
- SCTP (Stream Control Transmission Protocol): Provides a reliable, connection-oriented transport for WebRTC data
channels.
- STUN (Session Traversal Utilities for NAT): Helps WebRTC to determine the public IP address
of the peer behind a NAT.
- TURN (Traversal Using Relays around NAT): Helps WebRTC to relay traffic between peers when direct
connection is not possible.

> Security:
- WebRTC uses DTLS-SRTP for encryption and authentication of media streams.
- WebRTC uses ICE for NAT traversal and STUN for public IP address discovery.
- WebRTC uses TURN for relayed traffic when direct connection is not possible.
- Permissions: Browsers prompt users to grant permission to use camera and microphone, enhancing privacy and security.

> Scalability:
- WebRTC is designed to handle large-scale peer-to-peer communication.
- WebRTC uses ICE for NAT traversal, which helps to scale the system by reducing the number of
connections.
- WebRTC uses TURN for relayed traffic, which helps to scale the system by reducing the load
on the server.

> Performance:
- WebRTC is designed to provide low latency and high-quality media streams.
- WebRTC uses RTP (Real-time Transport Protocol) for media streaming, which provides low latency
- Bandwidth Management: WebRTC can adapt to changing network conditions, adjusting video quality and bitrate dynamically.
- Error Handling: WebRTC provides robust error handling, including error correction and recovery mechanisms.

### WebRTC Architecture:
- Browser: The client-side application that uses WebRTC APIs to establish a connection with another browser.
- Signaling Server: A server that facilitates communication between browsers by exchanging signaling messages.
- TURN Server: A server that relays traffic between browsers when direct peer-to-peer communication is not
possible due to NAT or firewall restrictions.
- STUN Server: A server that helps browsers discover their public IP addresses and NAT traversal.
### WebRTC Use Cases:
- Video conferencing: Use WebRTC for real-time video conferencing, such as Google Meet or
Skype.
- Live streaming: Use WebRTC for live video streaming, such as YouTube Live or Twitch.
- Online gaming: Use WebRTC for real-time communication in online games, such as multiplayer games or
real-time strategy games.
- File sharing: Use WebRTC for peer-to-peer file sharing, such as transferring large files between
browsers.

## SIP (Session Initiation Protocol)
SIP is a signaling protocol used for establishing, modifying, and terminating real-time communication sessions, such
as voice, video, and messaging applications. SIP is widely used in VoIP (Voice over Internet
Protocol) and UC (Unified Communications) systems.
> Components:
- SIP Client: The endpoint that initiates or responds to SIP requests.
- SIP Server: The server that handles SIP requests and forwards them to the destination SIP client.
- SIP Proxy: A server that forwards SIP requests between SIP clients and SIP servers.
- SIP Registrar: A server that keeps track of the current location of SIP clients and forwards SIP requests
to the correct SIP client.
> SIP Request Methods:
- INVITE: Used to initiate a new session.
- ACK: Used to acknowledge a received SIP message.
- BYE: Used to terminate a session.
- CANCEL: Used to cancel a pending INVITE request.
> SIP Response Codes:
- 100 Trying: The SIP server is trying to process the request.
- 180 Ringing: The SIP server has alerted the called party.
- 200 OK: The SIP server has accepted the request and the session is established.
- 404 Not Found: The SIP server cannot find the requested resource.
> SIP Use Cases:
- Voice over IP (VoIP): Use SIP for establishing and managing VoIP calls.
- Unified Communications (UC): Use SIP for integrating multiple communication channels, such as voice, video,
and messaging.
- Video conferencing: Use SIP for establishing and managing video conferencing sessions.
- Instant messaging: Use SIP for establishing and managing instant messaging sessions.

## RTP (Real-time Transport Protocol)
RTP is a protocol used for transmitting real-time data, such as audio and video, over IP
networks. RTP provides a way to transport real-time data in a way that is synchronized with the
clock of the sender.
> RTP Components:
- RTP Sender: The endpoint that sends RTP packets.
- RTP Receiver: The endpoint that receives RTP packets.
- RTP Packet: A packet that contains real-time data, such as audio or video.
> RTP Packet Structure:
- Header: Contains information about the packet, such as sequence number and timestamp.
- Payload: Contains the actual real-time data, such as audio or video.
> RTP Use Cases:
- Video conferencing: Use RTP for transmitting video and audio streams.
- Live streaming: Use RTP for transmitting live video and audio streams.
- Online gaming: Use RTP for transmitting real-time audio and video streams.
- Voice over IP (VoIP): Use RTP for transmitting voice streams.




## Interview Questions on HTTP, WebSocket and WebRTC
1. What is the primary difference between HTTP and WebSocket?
- Certainly. HTTP is a stateless request-response protocol used primarily for web page and API communication. Each request from the client is independent, and the server doesn't retain information about previous requests. In contrast, WebSocket is a full-duplex protocol that maintains a persistent connection, allowing for continuous two-way communication between the client and server. This makes WebSocket ideal for real-time applications like live chat or online gaming.

2. How does WebSocket handle real-time communication?
- WebSocket uses a persistent connection to enable real-time communication between the client and server. This connection
allows for bi-directional communication, enabling the server to send data to the client at any time,
and the client to send data to the server at any time. This makes WebSocket suitable for applications
that require continuous updates, such as live streaming or collaborative editing.

3. What are the key components in a WebSocket architecture?
- The key components in a WebSocket architecture include the client, server, security, connection management, message
handling, broadcasting, and authentication and authorization. The client establishes a WebSocket connection to the server, while
the server handles WebSocket connections, sends and receives messages in real-time, and implements security and connection management.

4. What are the different types of WebSocket messages?
- There are three types of WebSocket messages: text messages, binary messages, and ping and pong messages
- Text messages contain human-readable text, binary messages contain binary data, and ping and pong messages are
used for keep-alive and heartbeat mechanisms.

5. How does the handshake process work in WebSocket?
- The handshake process involves the client initiating a WebSocket connection by sending a WebSocket handshake request to the server
The server responds with a WebSocket handshake response, including the WebSocket protocol version and a unique connection ID
The client and server establish a WebSocket connection, enabling bi-directional communication.

6. How does WebSocket ensure security in data transfer?
- WebSocket uses the same security mechanisms as HTTP, including SSL/TLS encryption, to ensure secure data
transfer. Additionally, WebSocket supports authentication and authorization mechanisms to ensure that only authorized clients can establish a connection.

7. What are the different connection states in WebSocket?
- The different connection states in WebSocket are: open, closing, and closed. The open state indicates
that the connection is active and ready for communication, the closing state indicates that the client or server is
terminating the connection, and the closed state indicates that the connection is closed and no further data can
be sent or received.

8. How does WebSocket handle authentication and authorization?
- WebSocket supports authentication and authorization mechanisms, such as username and password authentication, token-based authentication, and
OAuth 2.0. These mechanisms ensure that only authorized clients can establish a connection and access protected
resources.

9. What are the advantages of using WebSocket over traditional HTTP?
- The advantages of using WebSocket over traditional HTTP include: real-time communication, bi-directional communication,
persistent connections, and reduced latency. These advantages make WebSocket suitable for applications that require
continuous updates and real-time communication.

10. How would you ensure scalability in a WebSocket-based application?
- For scalability in a WebSocket-based application, I'd implement load balancing with sticky sessions to ensure that each client consistently connects to the same server. Additionally, I'd use a message broker like Redis Pub/Sub or Kafka to manage the distribution of messages across different server instances. This approach helps maintain real-time communication while balancing the load.

11. Can you explain the concept of full-duplex communication in WebSocket?
- Full-duplex communication in WebSocket means that both the client and server can send data to each
other simultaneously, without waiting for a response. This is in contrast to traditional HTTP, which is a
request-response protocol where the client sends a request and the server responds with a response.

12. How does WebSocket handle errors and disconnections?
- WebSocket handles errors and disconnections by sending error messages to the client and server, and by
implementing a reconnect mechanism to automatically reconnect to the server in case of a disconnection.

13. Can you describe a scenario where WebSocket would be more suitable than traditional HTTP?
- A scenario where WebSocket would be more suitable than traditional HTTP is in a real-time gaming application where
players need to receive continuous updates from the server, such as player positions, game state, and other
relevant information.

14. How does WebSocket support broadcasting messages to multiple clients?
- WebSocket supports broadcasting messages to multiple clients through the use of a message broker like Redis Pub/Sub or
Kafka, which enables the server to send messages to multiple clients simultaneously.

15. Can you give an example of an application that would benefit from using both HTTP and WebSocket?
- A good example is a collaborative online document editing tool. The initial document load and user authentication can be handled via HTTP requests, ensuring that data is fetched and users are verified. For real-time collaboration features, like live editing and instant updates, WebSocket can be used to push updates to all connected clients simultaneously. This combination ensures efficient initial data transfer and responsive real-time interactions.

16. What is WebRTC?
- WebRTC (Web Real-Time Communication) is a set of APIs and protocols for real-time communication over peer-to-peer connections, enabling web applications to establish direct connections between browsers without the need for intermediaries like servers.
17. What are the key components of WebRTC?
- The key components of WebRTC are: PeerConnection, DataChannel, and MediaStream. Peer Connection manages the connection between peers, DataChannel enables data transfer between peers, and MediaStream handles audio and video streams.
18. How does WebRTC handle peer-to-peer connections?
- WebRTC handles peer-to-peer connections by establishing a direct connection between two peers, using ICE (Interactive Connectivity Establishment) to find the best path for the connection.
19. What is the role of STUN and TURN servers in WebRTC?
- STUN (Session Traversal Utilities for NAT) servers help peers discover their public IP addresses and port numbers, while TURN (Traversal Using Relays around NAT) servers act as relays for peers behind NATs to establish connections.
20. How does WebRTC handle audio and video streams?
- WebRTC handles audio and video streams by using the MediaStream API to capture and process media streams, and the PeerConnection API to establish and manage connections for media exchange.


### Questions on SIP RTP protocols
=====================================
1. What is SIP and how does it work?
- SIP (Session Initiation Protocol) is a signaling protocol used for establishing, modifying, and terminating
real-time communication sessions, such as voice, video, and messaging. It works by exchanging messages between
clients and servers to set up and manage communication sessions.
2. What is RTP and how does it work?
- RTP (Real-time Transport Protocol) is a protocol used for transmitting real-time data, such as
audio and video, over IP networks. It works by breaking down the data into packets, adding headers
and timestamps, and transmitting them over the network.
3. How do SIP and RTP work together?
- SIP and RTP work together to establish and manage real-time communication sessions. SIP is used for signaling
and session management, while RTP is used for transporting the actual media data.
4. What is the difference between SIP and RTP?
- SIP is a signaling protocol used for session management, while RTP is a transport protocol used for
transmitting real-time data.
5. Can you explain the concept of SDP in SIP?
- SDP (Session Description Protocol) is a protocol used in SIP to describe the media streams and
parameters of a session. It is used to negotiate the parameters of a session, such as the type
of media, the codec to use, and the bandwidth required.
6. How does SIP handle errors and disconnections?
- SIP handles errors and disconnections by using error codes and messages to indicate the status of a session
and by implementing a reconnect mechanism to automatically reconnect to the server in case of a disconnection.
7. Can you describe a scenario where SIP and RTP would be used together?
- A scenario where SIP and RTP would be used together is in a video conferencing application where SIP
is used to establish and manage the session, and RTP is used to transport the video and audio data
8. How does SIP support multiple media streams?
- SIP supports multiple media streams by using the SDP protocol to describe each stream and by using the
`m=` line in the SDP to specify the type of media and the port number to use
9. Can you give an example of an application that would benefit from using SIP and RTP together?
- A good example is a video conferencing application where SIP is used to establish and manage the session
and RTP is used to transport the video and audio data. This combination ensures efficient session management
and responsive real-time interactions.

### Advance Questions on above mentioned protocols
==============================================
1. How does WebRTC handle NAT traversal?
- WebRTC uses ICE (Interactive Connectivity Establishment) to handle NAT traversal, which involves discovering the public
IP address and port number of the peer behind the NAT, and then using STUN or TURN servers
2. What is the difference between WebRTC and SIP/RTP?
- WebRTC is a peer-to-peer protocol that uses WebRTC APIs to establish and manage connections,
while SIP/RTP is a signaling and transport protocol used for establishing and managing real-time communication sessions.
3. Can you explain the concept of ICE in WebRTC?
- ICE is a protocol used in WebRTC to handle NAT traversal by discovering the public IP address and
port number of the peer behind the NAT, and then using STUN or TURN servers to establish a
connection.
4. How does WebRTC handle audio and video streams?
- WebRTC uses the RTP protocol to transport audio and video streams, and the WebRTC APIs to
manage the streams and handle errors.
5. Can you describe a scenario where WebRTC would be used instead of SIP/RTP?
- A scenario where WebRTC would be used instead of SIP/RTP is in a web-based video
conferencing application where WebRTC is used to establish and manage the session
6. How does WebRTC support multiple media streams?
- WebRTC supports multiple media streams by using the `MediaStream` API to create and manage
media streams, and the `RTCSessionDescription` API to describe the media streams and parameters of a
session.
7. Can you give an example of an application that would benefit from using WebRTC?
- A good example is a web-based video conferencing application where WebRTC is used to establish and
manage the session and transport the video and audio data. This combination ensures efficient session management
and responsive real-time interactions.









