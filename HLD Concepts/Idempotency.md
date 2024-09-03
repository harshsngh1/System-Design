# All about Idempotency

Idempotency is a concept in computing, particularly in APIs, where performing the same operation multiple times results in the same outcome every time. In other words, no matter how many times you apply the operation, the result remains consistent and doesn't change after the first application.

## When to Use Idempotency:
- **Safe Operations:** Idempotency is crucial for operations where it's important to ensure that performing the same action multiple times doesn't lead to unintended side effects. This is often necessary in scenarios involving retries, such as network failures.
- **API Design:** When designing APIs, you should ensure that operations like GET, PUT, and DELETE are idempotent, so clients can safely retry requests without worrying about side effects.
- **Database Operations:** Idempotent operations are also important in database interactions, especially when dealing with transactions and concurrent updates.

## Points to Remember :
- GET, PUT, DELETE by default are idempotent in nature
- POST is not idempotent by default, we have to make it idempotent.
- Idempotency is not the same as atomicity, although they are related concepts.
- **GET Requests:** GET requests are inherently idempotent because they don't modify the server state
- **PUT Requests:** PUT requests are idempotent if they update the entire resource, but not if they update a specific field
- **DELETE Requests:** DELETE requests are idempotent because they remove the resource entirely, regardless of how many times you call them
- **POST Requests:** POST requests are not idempotent because they create a new resource each time
- **Idempotent Operations:** Idempotent operations are those that can be safely retried without causing unintended side effects.

## Making POST Request Idempotent
To make a POST request idempotent, you can use a combination of techniques such as using a unique identifier for each request, storing the request in a database, and checking if the request has already been processed before executing it.  
### Strategies to Make a POST Request Idempotent:
1. **Use a Unique Client-Generated ID:**
One common approach is to have the client generate a unique ID for the resource and include it in the POST request. The server then uses this ID to determine whether the resource already exists:
- How It Works:
    - Client generates a unique ID for the resource
    - Client sends the POST request with the unique ID
    - Server checks if a resource with the same ID already exists
    - If it does, server returns a 409 Conflict response
    - If it doesn't, server creates the resource and returns a 201/200 Created/ok response

2. **Idempotency Key:**
Another method is to use an idempotency key provided by the client in the request header. The server stores the result of the first request associated with that key and returns the same result for any subsequent requests with the same key.
- How It Works:
    - The client generates a unique idempotency key and includes it in the request header.
    - The server stores the result of the first request associated with that key.
    - For any subsequent requests with the same key, the server returns the stored result instead of processing the request again.

3. **PUT Instead of POST:**
Sometimes, you can replace a POST request with a PUT request to achieve idempotency. PUT requests are naturally idempotent since they are used to create or update a resource at a specific URL.  

Implementing Idempotency in APIs:
- Client-Side Responsibility: Clients need to generate unique IDs or idempotency keys for requests that need to be idempotent.
- Server-Side Responsibility: The server must track requests using these IDs or keys and ensure that duplicate requests return the same result without duplicating the action.  

## Important points : 
- Incase of parallel request, where two requests come simultaneously, we can implement mutual exclusion so that duplicate requests are not processed.
- We can use distributed locks to achieve this.
- In case of distributed system with multiple servers and with their own DB and all, we can simply use cache to store idempotent key and take care of the issue. As cache syncronisation is much faster than DB.
- We can also use message queue to handle the issue. Where we can put the request in the queue and then process it. If the same request comes again, we can simply ignore it or return cached result.
- We can also use the concept of "Last Writer Wins" to handle the issue. Where we can store the result of the first request associated with that key and return the stored result for any subsequent requests with the same key.


