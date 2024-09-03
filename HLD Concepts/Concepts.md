# Concepts of High Level Design

High level design is a process that involves creating a detailed plan for a system, application, or project
It involves breaking down the system into smaller components and identifying the relationships between them
High level design is used to identify the overall architecture of the system, including the hardware and software components.

Before starting to design a system, we first need to do BOE estimation as it will tell what components we need in our system. And also if we directly start designing system with components like load balancer, CDN and all the interviewer can ask question like why are you using this?
so here BOE estimation helps in finding if the component is even requried.
### Back of Envelop Estimation
Back of envelope estimation is a method used to estimate the cost and time required for a project. It involves making rough calculations and assumptions to get an initial estimate. Back of envelope estimation is used to get a rough idea of the project's feasibility and to identify potential problems.
> Considerations :
- Rough estimations are made
- Do not spend much time on estimations
- Keep assumption values simple

### CheetSheet
- char : 2 bytes
- long/double : 8 bytes
- int : 4 bytes
- float : 4 bytes
- boolean : 1 byte
- image : 300kb

```
For Calculation of traffic and load
        Traffic | Storage
-------------------------
3 zeros |Thousand| kb
6 zeros |million | MB
9 zeros |billion | GB
12 zeros|Trillion| TB
```

> These things we need to consider while designing a system:
- No of servers
- RAM
- Storage capacity
- Trade offs

## Points to keep in mind while Designing a HLD
If scenerio is that UI has to connect with a Server directly then only these ways it can do : 
- API (REST/GraphQL):
- WebSockets  
> Specific For Backend :
- Webhooks
- Message Queues  
> If frontend want to know status of its request then these are ways :
- Polling : Polling mein frontend periodic intervals pe server ko request bhejta hai taaki server se latest status ya updates mil sakein. Yeh approach simple aur easy to implement hoti hai, lekin network resources ka use bhi zyada hota hai.
    - Simple aur easy to implement hai, lekin frequent server requests ki zaroorat hoti hai jo network load badha sakta hai.
- Long Polling : Long polling mein frontend server ko request bhejta hai, lekin server response nahi dete, tab tak wahi server response dete jab tak ki data ready nai ho jaye. Yeh approach polling se better hota hai kyunki network resources ka use kam hota hai.
- Callbacks : Callbacks mein server frontend ko notify karta hai jab process complete hota hai ya update milta hai. Yeh approach generally WebSockets, Server-Sent Events (SSE), ya HTTP Long-Polling ke through implement kiya jata hai.

> Security between services in a system :
- mTLS (Mutual TLS): Secure communication between services using mutual TLS to ensure that both the client and the server verify each other’s certificates.
- OAuth2: Implement OAuth2 tokens for service-to-service authentication and authorization, ensuring that only authorized services can communicate with each other.
- Kubernetes Network Policies: Use network policies to restrict which services can communicate with each other. Only allow necessary traffic between specific services.
- JWT (JSON Web Tokens): JWT is preferable for internal service communication due to its stateless nature, reducing overhead and ensuring that each request can be authenticated without additional database lookups. JWTs also support claims, which can be used to enforce fine-grained access control.
- Recommendation: For internal services, JWT is often the best balance between security and performance. Ensure tokens are signed and encrypted to prevent tampering and interception.

> Trade-offs:
- Consistency vs. Availability: In certain non-critical operations, it might be better to prioritize availability (e.g., showing a claim status) over strict consistency, which can introduce delays.
- Storage Cost vs. Performance: Opt for slightly more expensive but faster storage solutions (e.g., S3 Standard) for recent claim data, while archiving old data to cheaper storage options like Glacier.
- Simplicity vs. Flexibility: While a microservices architecture provides flexibility, it also introduces complexity. You might trade off some flexibility for a more straightforward, monolithic approach in certain non-core areas to reduce operational overhead.

> Kafka
- Handling Multiple Readers: Ensure that the number of consumers in a consumer group is balanced with the number of partitions. Use Kafka's offset management to track which messages have been processed, ensuring no duplicates or missed messa