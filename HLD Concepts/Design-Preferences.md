# Design Preferences for designing a system

## Database Preferences
- A microservice dealing with a chat service like whatsapp where requirement is 
    - high data ingestion and persist of data
    - write heavy operation and specific kind of read operations
    > Then here we need a partitioned nosql DB like apache cassandra would be a goog option
- A micro service that handles auth related logic
    > Here we can have relational DB MySql with master replica pattern
- A microservice that deals with user profile in a social media website
    > Here we can use non relational db with master-replica like mongoDB
- A service that does the analytics work
    - this service will be a read heavy and will have heavy queries
    - And you will never want to run a heavy query on your transactional db
    > here we can use something like amazon redshift
- For storing videos and other formats of file
    > we can use a blob storage like AWS S3

## Database per service Pattern  

- Advantages
    - loosely coupled components
    - choose specific kind of DB for a particular service
        - Example : A profile managing service on social media uses a graph db to model a profile and for a search engine you can use elasticsearch.
    - Granular control and scaling individually
    - you can have certain compliance for sensitive data like PII data which needs encryption to store, so instead of encrypting whole database, you can just encrypt the data that is needed to be encrypted.
- Disadvantages
    - Cross service transation(discovery transaction) are complex and expensive(time and throughput)
        - Example : you will need to implement 2 phase commit across service for transaction
    - Conveying updates across service is difficult.
        - Example : In a social media website if a new post is made using post service with its own DB and now feeds service has to get it and show it on users feed and other connected to user, it has to be updated from post service that a new post has come up.
    - multiple infra components to manage.


## Using a ProxySQL
> What is a proxySQL
- ProxySQl sits as a proxy b/w the server/clients and MYSQL cluster. It manages the traffic for the SQL database. Here the API server makes the connection to proxySQL and proxySQL makes connection to DB.
- It does the following works
    - Load balancing for multiple databases or between the master and its replicas based on their read or write operations.
    - Caches the queries and results so that everytime database is not hit to run the same query.
    - Controls the Failover(if one DB is down then routes the traffic to the other DB).
    - Connection pooling snf connection multiplexing.
    - Enhances the security
    - Query routing