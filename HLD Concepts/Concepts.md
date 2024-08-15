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

