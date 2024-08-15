# Kafka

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
The Kafka producer API provides a simple way to send data to a Kafka topic. The API provides methods
for sending data to a topic, such as `send()` and `sendAsync()`, and also
provides methods for configuring the producer, such as `setBootstrapServers()` and `setKeySerializer
()`
### Kafka Consumer API
The Kafka consumer API provides a simple way to read data from a Kafka topic. The API provides methods
for subscribing to a topic, such as `subscribe()` and `unsubscribe()`, and also provides methods
for configuring the consumer, such as `setBootstrapServers()` and `setKeyDeserializer()`.
### Kafka Streams API
The Kafka Streams API provides a simple way to process data from a Kafka topic. The API provides methods
for creating a stream, such as `stream()`, and also provides methods for transforming the stream, such as `map()` and `filter()`.
### Kafka Connect API
The Kafka Connect API provides a simple way to integrate Kafka with external systems. The API provides methods for
creating a connector, such as `createConnector()`, and also provides methods for configuring the connector, such as `setBootstrapServers()` and `setKeySerializer()`.
### Kafka Streams Architecture
Kafka Streams architecture consists of the following components:
- **Kafka Streams**: Kafka Streams is a library that allows you to process data from a Kafka
topic. It provides a simple way to create a stream, transform the stream, and aggregate the stream.
- **Kafka Streams Processor**: A Kafka Streams processor is a component that processes data from a Kafka topic. It can be used to transform the data, filter the data, or aggregate the data.
- **Kafka Streams KTable**: A Kafka Streams KTable is a component that stores data from a Kafka topic in memory. It can be used to store data temporarily while it is being processed.
### Kafka Connect Architecture
Kafka Connect architecture consists of the following components:
- **Kafka Connect**: Kafka Connect is a library that allows you to integrate Kafka with external systems
- **Kafka Connect Connector**: A Kafka Connect connector is a component that integrates Kafka with an external system. It can be used to read data from an external system and write it to a Kafka topic




## Interview Questions

1. What is Kafka and what are its key features?
2. How does Kafka handle data replication and fault tolerance?
3. What is the difference between a topic and a partition in Kafka?
4. How does Kafka handle consumer groups and load balancing?
5. What is the role of a broker in a Kafka cluster?
6. How does Kafka handle data retention and deletion?
7. What is the difference between a producer and a consumer in Kafka?
8. How does Kafka handle data compression and encryption?
9. What is the role of ZooKeeper in a Kafka cluster?
10. How does Kafka handle high-throughput and low-latency data processing?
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