# Storage Types 

## SQL
- Structured Data:
    - SQL databases use a structured schema with predefined tables, columns, and data types.
    - Relationships between data are represented using foreign keys and joins.
- ACID Compliance:
    - SQL databases are ACID-compliant, ensuring transactions are processed reliably (Atomicity, Consistency, Isolation, Durability).
    - This is important for applications where data integrity and consistency are crucial (e.g., financial transactions).
- Query Language:
    - SQL (Structured Query Language) is a powerful, declarative language for querying and manipulating data.
    - It allows complex queries, joins, aggregations, and more.
- Vertical Scalability:
    - Typically, SQL databases scale vertically by adding more resources (CPU, RAM) to a single server.
    - Sharding is not well supported in SQL, it needs additional configuration.
    - Examples: MySQL, PostgreSQL, Microsoft SQL Server
### When to Use SQL:
- When data consistency, integrity, and relationships are critical (e.g., banking systems, e-commerce transactions).
- When you need to perform complex queries, especially with joins, aggregations, and nested queries.
- When your data has a well-defined structure and relationships, and the schema is unlikely to change frequently.
- Applications that require strict transactional support and reliability.

## NoSQL (Non-Relational Databases)
- Flexible Schema:
    - NoSQL databases allow for a dynamic schema, which means you can store unstructured or semi-structured data.
    - This flexibility is useful for handling large amounts of unstructured data or data with changing schema.
    - This flexibility makes it easier to store and retrieve data without a predefined structure.
- Horizontal Scalability:
    - NoSQL databases are designed to scale horizontally by adding more servers (nodes) to distribute the load.
    - This makes them ideal for handling large volumes of data and high traffic.
- Variety of Data Models:
    - Document Stores (e.g., MongoDB): Store data as JSON-like documents.
        - In document DB we can query on key as well as on value.
    - Key-Value Stores (e.g., Redis, DynamoDB): Store data as key-value pairs.
        - In Key-value DB we can only query on keys.
    - Column-Family Stores (e.g., Cassandra, HBase): Store data in columns instead of rows.
    - Graph Databases (e.g., Neo4j): Store data as nodes and relationships, ideal for graph-like data.
- Eventual Consistency:
    - Many NoSQL databases favor eventual consistency over immediate consistency, meaning data might not be consistent across all nodes immediately but will eventually become consistent.
### When to Use NoSQL:
- When you need to store and manage large volumes of data, such as in big data applications, social networks, or content management systems.
- When you need flexibility in your schema to adapt to changing requirements, like in agile development environments.
- When your application requires handling a high number of read/write operations per second, like in real-time analytics, IoT, or online gaming.
- When your application is distributed across multiple locations and requires data to be available even in case of partial network failures.
- When dealing with unstructured or semi-structured data that doesn’t fit well into a relational model (e.g., logs, user-generated content, JSON documents).
- When you need fast access to data with simple key-based lookups, like in caching mechanisms (e.g., Redis).

### Conclusion
SQL and NoSQL databases serve different purposes and are suited for different types of applications. SQL databases are
ideal for applications requiring strict data consistency, relationships, and complex queries, while NoSQL databases are better
suited for applications with flexible schema requirements, high scalability needs, and handling large volumes of unstructured
data. Understanding the trade-offs between these two database types is crucial for making informed decisions in software development.

## Database patitioning
Database partitioning is a technique used to divide a large database into smaller, more manageable pieces called partitions
It is used to improve performance, scalability, and maintainability of the database.
> Types of partitioning :
- Horizontal Partitioning(Sharding)
- Vertical Partitioning

### Horizontal Partitioning(Sharding)
Sharding, also known as horizontal partitioning, is a database partition approach that divides the database schema and distributes them across multiple instances or servers into smaller parts that are faster and easier to manage. When a database is sharded, a replica of the schema is created. This is then used to divide data to be stored in a shard based on a shard key. To make this possible, a special logic or identifier called a "shard key" is used to determine which specific instance or server holds the data to query.

```
Horizontal partitioning, yaani sharding, mein rows ko different tables ya servers mein distribute karte hain. Socho ek table mein bohot saari rows hain, hum us table ko horizontal partitions mein divide karenge based on some criteria like ID range or region.

Example:
Ek customer table hai jismein India ke 1 million customers hain.
Hum us table ko partitions mein divide kar sakte hain:
Partition 1: Customers with IDs 1 to 500,000
Partition 2: Customers with IDs 500,001 to 1,000,000
```
### Vertical Partitioning
Vertical partitioning, also known as column partitioning, is a database partitioning technique that involves dividing a table into smaller tables based on columns. This is done to reduce the amount of data that needs to be transferred and processed, which can improve performance.

```
Vertical partitioning mein hum table ki columns ko different tables mein distribute karte hain. Yaani rows toh same rehti hain, lekin columns ko alag-alag parts mein divide kar dete hain based on their usage.

Example:
Ek employee table hai jismein bohot saari columns hain:
Employee ID, Name, Address, Department, Salary, etc.
Hum is table ko vertical partitions mein divide kar sakte hain:
- Partition 1: Employee ID, Name, Address (columns related to personal details)
- Partition 2: Employee ID, Department, Salary (columns related to job details)
Is tarah se, jab humein sirf personal details chahiye hoti hain, toh hum Partition 1 ko access karte hain. Jab humein job details chahiye hoti hain, toh Partition 2 ko access karte hain. Isse performance better hoti hai kyunki unnecessary columns access nahi karte.
```
> Ensuring Consistency:
- Saga Pattern: Implement the saga pattern to manage distributed transactions, ensuring that either all steps in a transaction complete successfully, or none do, maintaining consistency across services.
- Eventual Consistency: Where absolute real-time consistency isn’t critical, design for eventual consistency to maintain system responsiveness. For example, claim status updates might propagate with a slight delay.
- Data Replication: For critical data, ensure that replicas are synchronized and that transactions are atomic and durable, even in distributed environments

> Ensuring ACID Properties:
- Use relational databases with strong transaction support (e.g., PostgreSQL) to manage concurrent transactions. Transactions will ensure that each operation is atomic, consistent, isolated, and durable.
- Implement row-level locking or optimistic concurrency control to handle concurrent updates to the claim status, ensuring that only one update can happen at a time for a given claim

## Redis

## Interview Question
### What is Indexing in a database?
Indexing in a database is a technique used to improve the speed of data retrieval operations. An index is a data structure that allows the database to find and access specific rows more quickly, without scanning the entire table.  
- **How It Works:** An index is typically created on one or more columns of a table. When a query is run, the database can use the index to quickly locate the rows that match the query criteria, rather than scanning every row in the table.  
- **Types of Indexes:**
    - Primary Index: Automatically created when a primary key is defined. It ensures that the primary key column is unique and is often the most efficient index.
    - Secondary Index: Created on non-primary key columns to speed up queries involving those columns.  
- **Trade-offs:**
    - Speed: Indexes speed up read operations but can slow down write operations (INSERT, UPDATE, DELETE) because the index needs to be updated whenever the data changes.
    - Space: Indexes require additional storage space, which can be significant for large tables.  
- **Usage Considerations:** Not every column should be indexed. Indexing is most beneficial for columns that are frequently used in WHERE, JOIN, ORDER BY, or GROUP BY clauses.
- **Data Structure for storing Index:** The data structure most commonly used to store indexes in a database is the B-tree or its variant, the B+ tree.
    - A B-tree is a self-balancing tree data structure that maintains sorted data and allows searches, sequential access, insertions, and deletions in logarithmic time. Each node in a B-tree can have multiple children, and keys are stored in an ordered fashion within the nodes. B-trees are used in databases because they keep the data sorted and allow searches, insertions, and deletions in logarithmic time.
        - **Reason :** Efficient Disk Access: These trees are designed to minimize disk reads. Since databases often deal with large amounts of data stored on disk, the B-tree/B+ tree structures are optimized for disk-based storage. 
    - Hash Table: Sometimes, hash indexes are used, especially when dealing with equality searches (=). Hash tables provide constant time complexity for lookups but are not efficient for range queries.
    - Bitmap Indexes: Used in cases where the number of distinct values is small, such as for columns with boolean values or low cardinality. Bitmap indexes are more compact and can be very fast for certain types of queries.
```
CREATE INDEX idx_employee_name ON employees(name);
```

