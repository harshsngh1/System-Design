# MicroService Design Patterns

## Monolithic Architecture
A monolithic architecture is a single, self-contained system that includes all the components and services needed to
run the application. This approach is simple to implement and maintain, but it can become complex and difficult
to scale as the application grows.
> Advantages:
- Simplicity: Easier to develop, test, and deploy initially.
- Faster Development: Less overhead in terms of communication between services.
- Performance: No network latency within the application as all components run within the same process.
> Disadvantages:
- Scalability: Difficult to scale individual components independently.
- Flexibility: Hard to change or replace individual components without affecting the entire application.
- Maintainability: Complex to maintain and debug due to the tight coupling between components.

## MicroService Architecture
A microservice architecture is a design approach where a large application is broken down into smaller, independent
services that communicate with each other using lightweight protocols. Each service is responsible for a specific
business capability and can be developed, tested, and deployed independently.
> Advantages:
- Scalability: Individual services can be scaled independently to meet changing demands.
- Flexibility: Easier to change or replace individual services without affecting the entire application.
- Maintainability: Simpler to maintain and debug due to the loose coupling between services.
> Disadvantages:
- Complexity: More complex to develop, test, and deploy due to the need for communication between services
- Overhead: Additional overhead in terms of communication between services, which can impact performance.
- Data Consistency: Ensuring data consistency across services can be challenging.
- Deployment: Requires robust DevOps practices for continuous deployment and monitoring.
- Transaction management is tough, as each service has its own DB and each of them can control transaction for their respective DBs but when a request comes and wants both service to update their DBs and if service A updates and service B fails to update it so in this was it is tough to manage
- Security: Each service needs to be secured individually, which can be challenging.

> Phases of Creating Microservices from a Monolithic or from scratch
1. Identify the business capabilities and services that need to be created.
2. Design the services and their interactions.
3. Develop the services independently.
4. Test the services individually and in combination.
5. Deploy the services in a production environment.
6. Monitor and maintain the services.

We have to choose various options in each phase to create a microservice
- Decomposition Pattern
    - Decompose by business capability(Microservice of billing team)
    - Decompose by Sub Domain(Voice Domain, SMS Domain, Platform Domain)
- Database
    - Database per microservice
    - Shared Database
- communication
    - via API
    - via Events
- Integration
    - API gateways
    - Service discovery
    - Monitoring and Logging
- Deployment
- Monitoring

> Microservices Architecture Challenges
1. Communication between services
2. Data consistency
3. Scalability
4. Security

> Microservices Architecture Best Practices
1. Use a service registry
2. Implement circuit breakers
3. Use load balancers
4. Use API gateways
5. Monitor and log services

> Microservices Architecture Design Principles
1. Single responsibility principle
2. Open-closed principle
3. Liskov substitution principle
4. Interface segregation principle
5. Dependency inversion principle



## Microservice Architecture Design Patterns
These patterns and techniques can be used individually or in combination to build scalable, resilient, and maintainable
microservices-based systems. However, each pattern has its own trade-offs and challenges, and careful consideration
should be given to the specific needs and constraints of the project.

### Strangler Pattern
The Strangler pattern is a technique used to gradually replace a legacy system with a new microservice-based
system. This can help with incremental migration and reduce the risk of a big-bang replacement. It means that we slowly move components of monolithic to microservice and slowly keep shifting the traffic of that component to microservice.
And we do this to all components of Monolithic and once all components of monolithic is shifted to microservice we delete monolithic.

### Saga Pattern(Data management in microservice)
The Saga pattern is a technique used to manage long-running business transactions that span multiple microservices.
It involves breaking down the transaction into a series of smaller, independent transactions, each of which is
managed by a separate microservice. If any of these transactions fail, the Saga pattern provides a way
to roll back the entire transaction and restore the system to a consistent state.

Database can have these two patterns basically
- Each micro service can have its own DB(mostly used)
    - Scaling is easy
    - Maintaining Acid is tough here (**Solved by SAGA**)
    - Running join query is also complicated (**Solved by CQRS**)
- Shared database between multiple microservices(not that successful)
    - scaling for individual service table is not possible
    - Making changes like deleting column is tough as everytime we will have to check backward compatibility
    - Maintaining ACID(transaction is easy)
    - Query Join is easy

> How Saga solved the problem of maintaining transaction between microservices?
The Saga pattern addresses the challenge of maintaining consistency across multiple microservices in a distributed transaction by breaking down a large transaction into a series of smaller, manageable transactions that are coordinated in a defined sequence. If any step fails, compensating transactions are executed to roll back the changes made by previous transactions, ensuring eventual consistency.
- Types of Sagas:
    - Choreography-Based Saga
    - Orchestration-Based Saga

**Choreography-Based Saga**
```
In this approach, there is no central coordinator. Each service involved in the saga listens for events and performs its local transaction. If successful, it emits an event for the next service in the sequence to consume.

Process:
Service A starts the transaction and publishes an event.
Service B listens for the event, performs its part, and publishes another event.
This continues until all services have completed their part of the transaction.

Failure Handling:
If a service fails, it triggers a compensating transaction to undo its changes and publishes a compensating event for previous services to handle their rollbacks.
```
**Choreography-Based Saga**
```
In this approach, a central orchestrator manages the workflow of the transaction. The orchestrator sends commands to each service to perform their local transactions and waits for responses.

Process:
The Orchestrator starts the transaction and sends a command to Service A.
Service A performs its transaction and replies to the orchestrator.
The orchestrator then commands Service B to proceed, and this continues for all services.

Failure Handling:
If a service fails, the orchestrator triggers compensating transactions by sending commands to the services involved to undo their changes in reverse order.
```

Example : 
```
Consider an e-commerce application with the following services:
- Order Service
- Payment Service
- Inventory Service
- Shipping Service
Choreography-Based Saga Example:
-- Order Service creates an order and publishes an "Order Created" event.
-- Payment Service listens for "Order Created," processes the payment, and publishes a "Payment Completed" event.
-- Inventory Service listens for "Payment Completed," updates inventory, and publishes an "Inventory Updated" event.
-- Shipping Service listens for "Inventory Updated," arranges shipping, and publishes a "Shipping Arranged" event.
If any service fails, it publishes a compensating event to roll back the previous steps.

Orchestration-Based Saga Example:
-- Orchestrator sends a "Create Order" command to the Order Service.
-- Order Service creates an order and responds to the orchestrator.
-- The orchestrator then sends a "Process Payment" command to the Payment Service.
-- Payment Service processes the payment and responds to the orchestrator.
-- This process continues through the Inventory Service and Shipping Service.
If any step fails, the orchestrator sends commands to perform compensating transactions in reverse order.
```
### CQRS
Command Query Responsibility Segregation (CQRS) is a design pattern that separates the handling of commands and
queries in an application. Commands are used to perform actions, while queries are used to retrieve data.
The Command Query Responsibility Segregation (CQRS) pattern helps solve the challenges of handling queries and commands in microservices by separating the read (query) and write (command) operations into different models(tables). This separation allows for optimized and efficient handling of both types of operations, catering to their specific needs and requirements.
- Command Model: Handles write operations (commands) that change the state of the application.
- Query Model: Handles read operations (queries) that retrieve data without modifying the state.

Example in Microservices Architecture :
```
Consider an e-commerce application with the following microservices:

- Order Service (Write Model)
- Customer Service (Read Model)
- Product Service (Write and Read Model)
Command Operations (Write Model)
A new order is placed:
-- Order Service receives the command to create a new order.
-- It performs necessary validations and processes the order.
-- The state of the system is changed, and events (e.g., "OrderCreated") are published.

Query Operations (Read Model)
A user wants to view their order history:
-- Customer Service receives a query for the user's order history.
-- It retrieves the necessary data from a read-optimized database, which might be a different schema or even a different type of database than the one used for write operations.
-- The query results are returned quickly due to the optimized data structure and indexing.
```
> Event Sourcing
CQRS is often combined with event sourcing to further enhance data consistency and traceability.
In event sourcing:
- All changes to the application state are stored as a sequence of events.
- The write model stores events that represent state changes.
- The read model can be built by replaying these events to construct the current state.
- `So in this way Read DB/ model keeps itself updates with the latest writes`

> Benefits of CQRS in Microservices
- Enhanced Performance: By optimizing read and write operations separately, each can be made more efficient.
- Improved Scalability: Independent scaling of read and write models allows for better resource allocation.
- Better Maintainability: Clear separation of concerns simplifies the codebase and makes it easier to manage and understand.
- Flexibility: Different storage solutions(multiple type of DBs) can be used for read and write operations, catering to their specific needs.


### Microservice Architecture Tools and Technologies
1. **Containerization**: Containerization tools like Docker provide a lightweight and portable way to deploy services
2. **Orchestration**: Orchestration tools like Kubernetes provide a way to manage and deploy services at scale
3. **Service Mesh**: Service mesh tools like Istio or Linkerd provide a way to manage communication between services
4. **API Gateway**: API gateway tools like NGINX or Amazon API Gateway provide a way to manage API requests and responses
5. **Event Streaming**: Event streaming tools like Apache Kafka or Amazon Kinesis provide a way to manage event-driven communication between services
6. **Cloud Platforms**: Cloud platforms like AWS, Azure, or Google Cloud provide a way to
deploy and manage services at scale
7. **CI/CD Tools**: CI/CD tools like Jenkins or GitLab CI/CD provide a way to automate the build, test, and deployment of services
8. **Monitoring and Logging**: Monitoring and logging tools like Prometheus or ELK Stack provide a way to monitor and log service performance and behavior
### Microservice Architecture Best Practices
1. **Loose Coupling**: Services should be loosely coupled to enable scalability and flexibility.
2. **Autonomy**: Services should be autonomous to enable independent deployment and scaling.
3. **Organized around Business Capabilities**: Services should be organized around business capabilities to enable clear responsibilities and boundaries.
4. **Scaling of Services**: Services should be designed to scale independently to enable efficient use of resources
5. **Decentralized Data Management**: Data should be managed in a decentralized manner to enable scalability
6. **API-First Design**: APIs should be designed first to enable clear and consistent communication between services
7. **Monitoring and Logging**: Services should be monitored and logged to enable visibility and troubleshooting.
8. **Continuous Integration and Continuous Deployment**: Services should be continuously integrated and deployed to enable rapid deployment and feedback.

