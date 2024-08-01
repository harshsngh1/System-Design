# CAP theorm

- CAP theorem states that it is impossible for a distributed data store to simultaneously guarantee all three of the
following properties:
- **Consistency**: Every read receives the most recent write or an error. This means that all nodes in a distributed system have the same data at the same time.
- **Availability**: Every request (read or write) receives a response, without guarantee that it contains the most recent write. The system is operational 100% of the time and responds to requests.
- **Partition tolerance**: The system continues to operate despite arbitrary partitioning due to network failures. This means the system can handle any network partition and continue functioning.
- CAP theorem is a trade-off between consistency and availability. If you want high availability, you may
have to sacrifice consistency.

### CAP theorem in simple words
Imagine you have a bank account and you are trying to transfer money from your account to your friend's
account. If the network is down, the system will still allow you to transfer money, but it
will not be able to confirm whether the money has been transferred or not. This is an example of
a partition-tolerant system.
It means system is up(available) even when there is a network failure but consistency is lost here
But if you want to ensure that the money has been transferred correctly, you would want a system that
guarantees consistency. This means that every node in the system has the same data at the
same time.
It means system is consistent and up(available) but will have to sacrifice partition tolerence means if there is network failure you will have to shout down system


> Examples : 
- CA Systems:
    - The system ensures that transactions are consistent and the service is available as long as there are no network partitions. If a partition occurs, the system might become unavailable to maintain consistency.
    - Example: In a partition, the bank might choose to shut down or limit certain functionalities to prevent inconsistency. This could mean users temporarily cannot access their accounts during the partition.
        - Google's Bigtable: It uses a distributed database system that is designed to be highly available
        - Amazon's Dynamo: It is a highly available and scalable NoSQL database system
- AP Systems:
    - The system remains available and can handle partitions, but it might return inconsistent data during the partition.
    - Example: The bank system remains up, but account balances might be temporarily inconsistent across nodes until the partition is resolved.
        - Amazon's S3: It is a highly available and scalable object storage system
        - Cassandra: It is a highly available and scalable NoSQL database system
- CP Systems:
    - The system remains consistent and can tolerate network partitions. However, it might sacrifice availability during the partition.
    - Example: If a partition occurs, the bank ensures transactions are consistent across available nodes, but it might reject some transactions until the partition is resolved to ensure consistency.
        - CockroachDB: It is a distributed relational database system that is designed to be highly consistent
        - Riak: It is a distributed database system that is designed to be highly consistent




