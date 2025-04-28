# API Designing

## What Makes a Good API?
A good API markdown should have the following characteristics:
- Consistency: Use consistent naming conventions, resource structures, and response formats.
- Simplicity: Keep the API simple to understand and use. Avoid overcomplicating with unnecessary endpoints or parameters.
- Versioning: Use versioning in your APIs (/v1/, /v2/) to ensure backward compatibility.
- Security: Implement proper authentication and authorization mechanisms (OAuth, API keys, etc.).
- Documentation: Provide clear and concise documentation, preferably using tools like Swagger or Postman.
- Error Handling: Implement robust error handling to provide meaningful error messages and status codes.
- Scalability: Design the API to scale with the growth of your application or service.
- Maintainability: Make it easy to maintain and update the API without breaking existing functionality.
- Interoperability: Ensure the API can be used by different clients and platforms (web, mobile apps, etc.).

##  HTTP Status Codes and When to Use Them
Here's a list of common HTTP status codes and when to use them:
- 200 OK: The request was successful.
- 201 Created: A new resource was created.
- 204 No Content: Request succeeded but no content to return; often used with DELETE.
- 400 Bad Request: Client-side input fails validation (e.g., missing fields).
- 401 Unauthorized: Authentication is required and has failed or not provided.
- 403 Forbidden: The client does not have permission to access the resource.
- 404 Not Found: The requested resource does not exist.
- 405 Method Not Allowed: The requested method is not supported for the resource.
- 409 Conflict: Conflicts with the current state of the resource (e.g., duplicate data).
- 500 Internal Server Error: A server-side error occurred.
- 503 Service Unavailable: The server is currently unavailable (e.g., overloaded or down for maintenance).

## Custom Error Codes
When to Use: Use custom error codes when you need to provide more granular feedback than standard HTTP status codes allow. For example, if you have multiple validation errors, you might return a 400 Bad Request with a custom error code for each field.

## Types of APIs
1. REST (Representational State Transfer):
    - Most common; uses standard HTTP methods (GET, POST, PUT, DELETE).
    - Stateless; each request is independent.
    - Use when you need simple, scalable, and standard communication.
    - Golang: Use libraries like net/http, gorilla/mux for routing.
2. GraphQL:
    - Allows clients to request exactly what they need, no more, no less.
    - Single endpoint for all operations; powerful for complex queries and relationships.
    - Use when you need flexibility and efficiency in data retrieval.
    - Golang: Use graphql-go, gqlgen.
3. gRPC:
    - Uses HTTP/2 for communication; efficient and faster than REST.
    - Strongly typed and uses protocol buffers for data serialization.
    - Use for high-performance services, particularly in microservices architectures.
    - Golang: Use the grpc package along with protobuf.

## Best Practices
- **Pagination:** Implement pagination for endpoints that return large sets of data to avoid overwhelming clients or servers.
- **Rate Limiting:** Protect your API from abuse by implementing rate limiting.
- **Caching:** Use caching strategies (e.g., Redis, HTTP caching) to reduce server load and improve response times.
- **Idempotency:** Ensure that certain requests (like POST or DELETE) can be safely retried without causing unintended side effects.
