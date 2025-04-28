# Interview Questions

1. Suppose a server has two endpoints, GET and POST and two uses sent request simultaneously then what will happen with server.  
How does a server handle requests in parallel, and how does it create threads? Specifically, how does this work in Golang, and how would it be done without using goroutines?  
```
In Golang, servers typically handle parallel requests using goroutines. Goroutines act like lightweight threads, allowing the server to handle multiple requests simultaneously. However, if you're not using goroutines, the Golang server will handle requests sequentially.

Golang's net/http package internally uses an efficient concurrency model where it maintains a worker pool to handle requests in parallel. As soon as a request comes in, it is assigned to a worker, which handles the request. These workers internally may use goroutines, but if you're working without goroutines, each request would be executed sequentially on the main thread.
```
2. Multiple Pods aur Single DB ke beech updates kaise manage hoti hain?
```
In a distributed system, multiple pods can update a single database by using a locking mechanism or a transaction
Agar multiple pods ek hi service ke liye kaam kar rahe hain, lekin unke paas ek hi database instance hai, to updates ka management is tarah hota hai:
- Transactions: Database transactions ensure karte hain ki agar ek pod ne data update kiya, to woh change atomic tareeke se ho. Matlab ya to pura update hoga ya kuch bhi nahi hoga, which prevents partial updates.
- Locking Mechanism: Database mein row-level ya table-level locks use hote hain, jisse ensure kiya ja sake ki ek pod jab update kar raha hai, to doosra pod ussi data ko simultaneously modify na kare.
- Eventual Consistency: Kuch systems mein eventual consistency hoti hai, jisme har pod apne local state ko periodically sync karta hai. Agar ek pod ne data update kiya, to doosre pods apne aap ko us update ke according sync karenge.
- Load Balancing: Pods ko load balancer ke through manage kiya jata hai, jisse different pods ko different requests assign hoti hain. Agar Pod A ne update kiya hai, to Pod B doosri request handle karega, jo conflict create hone se bachata hai.

```
3. Suppose we have a service A that receives an image and there is an OCR service which processes the image and returns data to the service A, what is best way to establish connection between Service A and OCR as OCR can take several minutes to process image but Service A has to serve other requests as well.
```
Agar Service A ek image receive karti hai aur usse OCR service se process karna hai jo ki kaafi time le sakti hai, to best approach yeh hogi:
- Asynchronous Communication: Service A request ko OCR service ke paas asynchronous tareeke se bheje, jaise ki Message Queue (RabbitMQ, Kafka). Matlab Service A request bhejne ke baad free ho jayegi aur doosri requests ko handle kar payegi.
- Polling ya Webhook: OCR service jab processing complete kar legi, to Service A ko result ya to polling ke through le sakta hai ya phir OCR service ek webhook implement kar sakti hai jo Service A ko notify karegi jab processing complete ho jayegi.
- Separate Worker Service: Ek worker service banayi ja sakti hai jo OCR requests ko handle kare, aur jab kaam ho jaye to result ko Service A ko wapas bheje.
```
4. MongoDB ko read-heavy aur write-heavy database kyun kaha jata hai?
```
MongoDB ko read-heavy aur write-heavy DB isliye kaha jata hai kyunki:

- Horizontal Scalability: MongoDB ko sharding ke through horizontally scale kiya ja sakta hai, jisse large datasets efficiently handle ho jate hain. Reads aur writes ko distribute kiya ja sakta hai across multiple shards.

- Flexible Schema: MongoDB ki schema-less nature se writes aur reads zyada efficient hote hain jab aapko frequent schema changes ya large data reads/writes karne padte hain.

- In-memory Storage: MongoDB ka in-memory storage model reads ko bahut fast banata hai.

MySQL bhi master-slave architecture ke saath scale kiya ja sakta hai, lekin MongoDB ka model zyada naturally suited hai read/write-heavy applications ke liye kyunki uska sharding aur replication model thoda advanced hai.
```
5. Postgres aur MySQL ke major differences kya hain?
```
Postgres aur MySQL dono relational databases hain lekin:

- Advanced Features: Postgres advanced features provide karta hai jaise JSONB data type, Full-Text Search, Custom Data Types, aur Concurrency Control.

- ACID Compliance: Dono databases ACID compliant hain, lekin Postgres ka implementation zyada robust mana jata hai complex transactions ke liye.

- Indexing: Postgres zyada advanced indexing options provide karta hai jaise Partial Indexes, GIN, GIST indexes, jo complex queries ko efficiently handle karte hain.

- Community Support: MySQL ki community support bahut strong hai lekin Postgres bhi rapid growth dekh raha hai recent years mein, especially in open-source communities.
```
6. Java aur Golang mein se microservice ke liye kab aur kyu choose karoge?
```
Agar tumne dono Java aur Golang pe kaam kiya hai, to microservice ke liye:

- Golang: Golang ko choose karoge agar tumhe fast performance chahiye, lightweight concurrency, aur simple deployment process. Golang ki simplicity aur speed usse microservices architecture ke liye ideal banati hai.

- Java: Java ko choose karoge agar tumhe zyada enterprise-level features chahiye, JVM ecosystem ka advantage lena hai, ya phir tumhari team Java pe zyada comfortable hai. Java ke mature frameworks jaise Spring Boot microservices banane mein bahut help karte hain.

Conclusion: Golang tab use karo jab tumhe efficient, low-latency, aur lightweight services build karni ho. Java use karo agar tumhe large-scale enterprise systems build karne hain jo ki JVM ecosystem ka poora benefit le sakte hain.
```
7. Suppose we have a service that needs to handle a large number of concurrent requests, what is best approach to handle this scenario?
```
Agar aapko ek service hai jo ki large number of concurrent requests handle karni hai to best approach yeh hai:
- Horizontal Scaling: Service ko horizontally scale karna hai, jisse aapko zyada resources allocate karne padenge aur aapko large number of requests handle karne ke liye zada flexibility milegi.
- Load Balancing: Service ko load balancer ke through distribute karna hai, jisse requests ko evenly distribute kiya ja sake aur service ko overload na ho.
- Caching: Service ko caching implement karna hai, jisse frequently accessed data cache mein store kiya ja sake aur service ko load reduce kiya ja sake.
```
8. What is Idempotency in APIs? And where is used?
```
Idempotency refers to the property of an operation where performing the same operation multiple times results in the same outcome as performing it once. In APIs, an idempotent operation can be called multiple times without changing the result beyond the initial application.
When to Use Idempotency: 
- Safe Repeats: Idempotency is crucial in scenarios where a client might send the same request multiple times, either due to network issues or client retries. Examples include:
    - Payment processing: Ensures that a payment isn't processed multiple times.
    - Resource creation: Prevents duplicate resource creation.

- API Methods: Typically, HTTP methods like GET, PUT, and DELETE are idempotent, while POST is not inherently idempotent.
    - GET: No matter how many times you fetch a resource, the result should be the same.
    - PUT: Updating a resource should result in the same resource state, even if the request is repeated.
    - DELETE: Deleting a resource should result in the resource being removed, and further delete attempts should have no effect.

Implementation :
Idempotency Key: Implement an idempotency key in requests, particularly in operations that might change the state (like POST). This key ensures that even if the request is retried, the server will recognize it as a duplicate and handle it accordingly.
```