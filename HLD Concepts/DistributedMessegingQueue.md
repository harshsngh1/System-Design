# Distributed Messaging Queue(Kafka and RabbitMQ)

## Advantages of using messaging Queue
- Asynchronous Processing
- Retry Mechanism
- Fault Tolerance
- Pace Matching

> **NOTE :** Kafka is a pull based queue and RabbitMQ is push based Queue  

## KAFKA
Apache Kafka is an open-source distributed event streaming platform. It is designed for building real-time data pipelines and streaming applications. Kafka is highly scalable, fault-tolerant, and allows you to publish and subscribe to streams of records in a similar way to a messaging system
### Key Concepts
- Topics: Kafka topics are categories to which records are published. Each topic is split into partitions to allow for parallel processing.
- Producers: Applications that publish (write) records to Kafka topics.
- Consumers: Applications that subscribe to (read) records from Kafka topics.
- Brokers: Kafka servers that store data and serve clients. Each Kafka cluster consists of multiple brokers to provide fault tolerance and high availability.
- Partitions: Each topic is divided into partitions, which are the basic unit of parallelism in Kafka. Each partition is an ordered, immutable sequence of records.
- Offsets: The position of a record within a partition. Each record within a partition has an offset, which is a unique identifier.
- Consumer Groups: Groups of consumers that work together to consume records from a topic. Each record is processed by only one consumer within the group, which allows for load balancing.
### Features
- High Throughput: Kafka can handle large volumes of data with very low latency.
- Scalability: It can scale horizontally by adding more brokers to the cluster.
- Durability: Data in Kafka is replicated across multiple brokers, ensuring no data loss even if some brokers fail.
- Fault Tolerance: Kafka can automatically handle the failure of nodes within the cluster.

## Kafka Architecture
Kafka architecture consists of the following components:
- **Broker**: A Kafka broker is a server that hosts one or more topics. Each broker maintains a list of partitions for each topic and is responsible for replicating the data across the cluster. Brokers handle all requests from producers, consumers, and other brokers to manage data storage and replication.
- **Producer**: A producer is an application that sends data to a Kafka topic. Producers can send data to one or more topics and can be configured to send data to multiple partitions within a topic. Producers handle the serialization of messages and can use different compression algorithms to optimize performance.
- **Consumer**: A consumer is an application that reads data from a Kafka topic. Consumers subscribe to one or more topics and can read data from multiple partitions within those topics. Consumers handle the deserialization of messages and can join consumer groups for load balancing and fault tolerance.
- **ZooKeeper**: ZooKeeper is a centralized service for maintaining configuration information, naming, providing distributed synchronization, and group services. In Kafka, ZooKeeper is used for broker coordination, leader election for partitions, and maintaining metadata.

### Kafka Cluster
A Kafka cluster is a collection of brokers working together to store and serve data. Each broker in the cluster maintains a list of partitions for each topic and is responsible for replicating data. The cluster uses ZooKeeper for coordination, leader election, and configuration management.
### Kafka Producer
A Kafka producer sends data to Kafka topics. Producers can send data to multiple topics and partitions, use different serialization formats (e.g., JSON, Avro), and apply various compression algorithms. Producers ensure data delivery through configurable acknowledgment settings.
### Kafka Consumer
A Kafka consumer reads data from Kafka topics. Consumers can subscribe to multiple topics and read from various partitions within those topics. They can use different deserialization formats and are often part of consumer groups for parallel processing and fault tolerance.
### Kafka Consumer Group
A Kafka consumer group consists of multiple consumers working together to consume data from a topic. Kafka ensures each record is processed by only one consumer within the group, enabling load balancing. Consumer groups support different assignment strategies, such as round-robin or sticky assignment.


### Kafka Producer API
The Kafka producer API provides a simple way to send data to a Kafka topic. The API provides methods for sending data to a topic, such as `send()` and `sendAsync()`, and also provides methods for configuring the producer, such as `setBootstrapServers()` and `setKeySerializer()`
### Kafka Consumer API
The Kafka consumer API provides a simple way to read data from a Kafka topic. The API provides methods for subscribing to a topic, such as `subscribe()` and `unsubscribe()`, and also provides methods for configuring the consumer, such as `setBootstrapServers()` and `setKeyDeserializer()`.
### Kafka Streams API
The Kafka Streams API provides a simple way to process data from a Kafka topic. The API provides methods for creating a stream, such as `stream()`, and also provides methods for transforming the stream, such as `map()` and `filter()`.
### Kafka Connect API
The Kafka Connect API provides a simple way to integrate Kafka with external systems. The API provides methods for creating a connector, such as `createConnector()`, and also provides methods for configuring the connector, such as `setBootstrapServers()` and `setKeySerializer()`.


### Kafka Streams Architecture
Kafka Streams architecture consists of the following components:
- **Kafka Streams**: Kafka Streams is a library that allows you to process data from a Kafka topic. It provides a simple way to create a stream, transform the stream, and aggregate the stream.
- **Kafka Streams Processor**: A Kafka Streams processor is a component that processes data from a Kafka topic. It can be used to transform the data, filter the data, or aggregate the data.
- **Kafka Streams KTable**: A Kafka Streams KTable is a component that stores data from a Kafka topic in memory. It can be used to store data temporarily while it is being processed.
### Kafka Connect Architecture
Kafka Connect architecture consists of the following components:
- **Kafka Connect**: Kafka Connect is a library that allows you to integrate Kafka with external systems
- **Kafka Connect Connector**: A Kafka Connect connector is a component that integrates Kafka with an external system. It can be used to read data from an external system and write it to a Kafka topic

# Working of KAFKA
Kafka works as follows:  
1.  **Producer**: The producer want to send a data into kafka, the data with have the following things :
-   Key(Optional): The key is the unique identifier for the data(used in case of sending data in particular partition) 
-   Value: The value is the actual data that we want to send
-   Topic: The topic is the name of the topic where we want to send the data
-   Partition(Optional): The partition in which the data is to be pushed(case of reserved partition)
2.  **Broker**: The producer will send the data to the broker, the broker will then
-   Store the data: The broker will store the data in the topic
-   Replicate the data: The broker will replicate the data to other brokers in the cluster
3.  **Consumer**: The consumer will subscribe to the topic and will read the data from the broker
4.  **Consumer Group**: The consumer will be part of a consumer group, the consumer group will ensure that each record is processed by only one consumer within the group
5.  **Offset**: The consumer will maintain the offset of the last message it has read, the offset will be used to determine which message to read next
6.  **Commit**: The consumer will commit the offset after it has read the message, this will ensure that the message is not read again by another consumer in the group
7.  **Failover**: If a consumer fails, the consumer group will automatically failover to another consumer in the group
8.  **Rebalance**: If a new consumer joins the group, the consumer group will rebalance the partitions among the consumers in the group
9.  **Message**: The message will be stored in the topic, the message will have the following things :
-   Key: The key is the unique identifier for the message
-   Value: The value is the actual message
-   Timestamp: The timestamp is the time when the message was sent
10. **Partition**: The message will be stored in a partition, the partition will be determined by the key of the message
11. **Replication**: The message will be replicated to other brokers in the cluster, the replication will be determined by the replication factor of the topic
12. **Consumer Lag**: The consumer lag is the difference between the last committed offset and the current offset, the consumer lag will be used to determine how far behind the consumer is from the producer
13. **Producer Latency**: The producer latency is the time it takes for the producer to send the message to the broker, the producer latency will be used to determine how fast the producer is sending the messages
14. **Broker Latency**: The broker latency is the time it takes for the broker to store the message, the broker latency will be used to determine how fast the broker is storing the messages.

> **Note :** From kafka 2.8.0, kafka can be used without zookeeper but versions below that will require zookeeper even with single broker kafka. From version 2.8.0 kafka hai KRaft mode, which removes the dependency on ZooKeeper for managing metadata and cluster coordination

## Interview Questions

### What is Kafka and what are its key features?
Apache Kafka is a distributed event streaming platform, primarily used for real-time data pipelines and streaming applications. It was originally developed by LinkedIn and later became an open-source project.  
**Key Features:**
- High Throughput: Kafka can handle large amounts of data with low latency.
    - Kafka is designed to handle a large volume of messages per second. Its architecture allows for high throughput by efficiently managing data storage and retrieval.
- Scalability: Kafka is horizontally scalable, allowing you to add more nodes to scale it up.
- Fault Tolerance: Data is replicated across multiple brokers to ensure reliability.
- Durability: Messages are stored on disk and can be persisted for configurable retention periods.
    -  Kafka uses a log-based storage mechanism, where messages are written to disk in a sequential manner. This sequential write pattern is much faster than random writes, which are common in traditional databases.
- Distributed Architecture: Kafka runs as a cluster on one or more servers, which makes it highly available and reliable.

### What is the difference between Kafka and traditional messaging systems like RabbitMQ or ActiveMQ


### How does Kafka handle data replication and fault tolerance?
Kafka handles replication and fault tolerance via replicated partitions. Each partition of a topic is replicated across multiple brokers (servers).
- **Replication Factor**: Each message is replicated to multiple brokers, which ensures that data is not lost in case of a broker failure.
- **Partitioning**: Messages are divided into partitions, which are distributed across multiple brokers.
- **Leader-Follower Replication**: Each partition has one leader and multiple followers. The leader handles all reads and writes, and the followers replicate the data from the leader.
- **Broker Failover**: If a broker goes down, a follower can take over as the leader (this ensures fault tolerance).

### What is the difference between a topic and a partition in Kafka?
A topic is a high-level concept that represents a stream of messages, while a partition is a low-level concept that represents a specific subset of messages within a topic.
- Topic: A topic is a logical channel to which records are sent. It's like a stream or a queue.
- Partition: Each topic can be split into multiple partitions. A partition is a subset of a topic, and each partition is a sequential log where records are written. Partition are physical units where actually records/data are published.  
Partitioning allows Kafka to scale horizontally because it can store partitions across multiple brokers. It also helps in parallel processing since each partition can be consumed by different consumers.






### Answer Key
1. Kafka is an open-source distributed event streaming platform with high throughput, scalability, durability, and
fault tolerance.
2. Kafka handles data replication and fault tolerance by replicating data across multiple brokers and automatically handling node failures.
3. A topic is a category of records, while a partition is a subset of records within a
topic, allowing for parallel processing.
4. Consumer groups work together to consume records from a topic, with each record processed by only one
consumer within the group, allowing for load balancing.
5. A broker is a Kafka server that stores data and serves clients, providing fault tolerance and high
availability.
6. Kafka handles data retention and deletion through configurable retention policies and time-based deletion.
7. Producers publish records to Kafka topics, while consumers subscribe to and read records from Kafka topics
8. Kafka handles data compression and encryption through built-in support for various compression algorithms and encryption methods.
9. ZooKeeper is used to manage Kafka cluster configuration, node registration, and leader election.
10. Kafka handles high-throughput and low-latency data processing through its scalable architecture and optimized data
processing algorithms.

### Can you explain how Apache Kafka is fault-tolerant?
"Apache Kafka is designed with several key features to ensure fault tolerance:
Data Replication: Each partition in a Kafka topic has multiple replicas. One replica acts as the leader, handling all reads and writes, while the others are followers. If the leader fails, one of the followers automatically takes over, ensuring data availability.
Broker Failover: Kafka clusters consist of multiple brokers. If a broker goes down, the partitions it managed are automatically reassigned to other brokers. This reassignment process is coordinated by Zookeeper, which Kafka uses for managing cluster metadata and performing leader elections.
Consumer Offsets: Kafka keeps track of the read positions of consumers using consumer offsets stored in a special topic called``` __consumer_offsets```. This allows consumers to resume processing from the last committed position after a failure.
High Availability Architecture: Kafka brokers can be deployed across multiple data centers or availability zones. This geographical distribution helps maintain operations even if an entire data center fails.

### How does Kafka manage multiple consumers of one topic and ensure that data is either read once when there are multiple consumers of the same service, or read by multiple different consumers?
"Kafka uses the concept of consumer groups to manage multiple consumers of the same topic efficiently. Here’s how it works:
1. Consumer Groups:
    - Consumers subscribe to topics as part of a consumer group. Each consumer group is identified by a unique group ID.
    - Within a consumer group, Kafka ensures that each partition of the topic is consumed by only one consumer at a time. This means that data in each partition is read exactly once by one of the consumers in the group, ensuring load balancing and parallel processing.
2. Read Once by Multiple Consumers:
    - If you want different services to process the same data independently, each service should be part of a different consumer group. Each consumer group gets its own copy of the data from the topic.
    - For example, if you have two different services, Service A and Service B, each with its own consumer group (Group A and Group B), Kafka will ensure that both groups get all the data from the topic. This way, Service A and Service B can process the same data independently without any interference.
By using consumer groups in this way, Kafka provides flexibility in data consumption:
- Single Group: Ensures data is processed only once by one of the instances in the group. 
- Multiple Groups: Ensures data is processed independently by different services.

### How to handle request-response communication with message queues?
With a message queue, you can let two services talk to each other (request-response) asynchronously. This approach is quite important for long-running tasks. Also, no synchronous calls means less chance of a single service bringing down the application.  
"Apache Kafka is designed for event-driven, asynchronous communication, making it suitable for request-response patterns.
Here’s how you can handle request-response communication with Kafka:
1. Use a separate topic for requests and responses. 
2. When a client sends a request, it publishes a message to the request topic. 
3. The server consumes the request message, processes it, and publishes a response message to the response topic. 
4. The client subscribes to the response topic and consumes the response message when it arrives.
This approach decouples the request and response, allowing for asynchronous processing and scalability. It also enables load balancing and fault tolerance, as multiple servers can process requests concurrently.  
**Follow up Question :** 
- What if there are multiple requester and responder instances? How do you relate a request and response across multiple ephemeral instances?
    - Kafka provides a few ways to handle this scenario: 
    1. **Use a unique identifier**: Include a unique identifier in the request message that the responder can use to match the response with the original request. This can be a UUID or a unique transaction ID 
    2. **Use a correlation ID**: Similar to the unique identifier, use a correlation ID in the request message that the responder can use to match the response with the original request.
    ```
    Suppose there is an Order Service and Payment Service that interact in an async request-reply model.

    A customer places an order through one instance of the Order Service. It generates a unique correlation ID for this order, storing the corresponding data in a database, distributed cache, or even a local instance-level HashMap.
    Next, it sends a payment request message to the Payment Service along with the correlation ID.
    The Payment Service (a particular instance) processes the payment and sends the response to the reply queue. The response message contains the same correlation ID.
    The Order Service (same or another instance) picks up the response message. It uses the correlation ID in the message to match the response to the original order request and takes the necessary action.


    At this point, you may question the need for correlation ID. The same can be accomplished with the order ID.
    However, the correlation ID is useful when there are multiple orders being processed concurrently. It helps in distinguishing between the responses for different orders.
    - Multiple payment requests can be sent for the same order (retries, partial payments, etc). A unique correlation ID/request helps match them properly.
    - The correlation ID separates the routing logic from the business context (like Order ID).
    - Correlation IDs make it easy to trace the flow of the request across multiple services.
    ```

### When do you use a pull based Queue and a push based Queue?
1. Push-Based Queue (Producer-driven delivery) : In a push-based queue, the producer (sender) pushes messages to consumers (receivers) automatically. The queue actively sends data to consumers without them having to request it.  
- When to use a Push-Based Queue:  
    - **Real-time or near-real-time requirements:** When data needs to be processed as soon as it’s available (e.g., live notifications, stock price updates).
    - **Low message latency:** If it’s critical that messages are delivered and processed as quickly as possible.
    - **Known, constant processing power:** When the consumers have enough capacity to handle the incoming data rate.
- Examples of Push-Based Queue use cases:
    - Push notifications: Mobile or web notifications sent as soon as an event occurs.
    - Real-time stock price updates: Systems like stock trading platforms that need immediate updates.
    - Monitoring/alert systems: Systems that require immediate alerts when certain thresholds are crossed (like server downtime notifications).
2. Pull-Based Queue (Consumer-driven delivery) : In a pull-based queue, the consumer (receiver) pulls messages from the queue whenever it’s ready to process them. The queue holds the messages until the consumer actively requests (pulls) them.
- When to use a Pull-Based Queue: :
    - **Variable or unknown workload:** If the rate at which consumers can process messages is unpredictable (e.g., varying traffic).
    - **Load management:** When you want consumers to fetch messages at their own pace, preventing overload and making the system more scalable.
    - **Batch processing:** When messages can be processed in bulk (e.g., batch jobs or periodic data analysis).
- Examples of Pull-Based Queue use cases:
    - Background jobs: Tasks like email sending or data aggregation, where immediate processing isn't required.
    - Video transcoding: Where consumers (transcoding servers) pull tasks at their own pace based on available capacity.
    - Order processing: E-commerce platforms where orders are processed based on capacity and priority.
    - Data pipelines: Consumers pull data when ready to process it (e.g., in ETL pipelines).
