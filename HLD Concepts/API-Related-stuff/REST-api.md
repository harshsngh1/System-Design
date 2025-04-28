# REST APIs

- REST is Representational state transfer
- It sets the sepcifications for the communication between `client` and `server`
- **Everything in REST is a resource**  
    - Example in a library management app student,books,id card everything is a resource
- REST gives clients a flexiblity to ask data from server in a representation that it wants, it can be csv or json or xml or simple text.
![HLD](/HLD%20Concepts/Resources/Screenshot%202025-02-28%20132516.png)
- With REST you can use any protocol but it is generally used with `http`
    - HTTP has these verbs GET, PUT, POST and DELETE.
    - Example : DELETE/user/1
    - **with HTTP verbs we can multiplex**
        - Example : 
            - GET  student/1
            - POST student/1
    - Http has good tooling already available, which reduces over head of inventing something new
![HLD](/HLD%20Concepts/Resources/Screenshot%202025-03-01%20154526.png)
