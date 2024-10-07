# All about various security measures

There are two types of Authentication : stateful and stateless.  
- Statefull : Sessions and cookies
- Stateless : JWT tokens

### Authentication
Authentication is the process of verifying the identity of a user. It is a crucial aspect of security in web applications. There are several types of authentication methods, including:
- **Username and Password**: This is the most common method of authentication, where a user enters their username and password to access a system or application. 
- **Two-Factor Authentication (2FA)**: This method requires a user to provide two different  forms of verification, such as a password and a fingerprint or a code sent to their phone.
- **Single Sign-On (SSO)**: This method allows users to access multiple applications with a  single set of login credentials.
- **Multi-Factor Authentication (MFA)**: This method requires a user to provide multiple forms  of verification, such as a password, fingerprint, and code sent to their phone.
- **Biometric Authentication**: This method uses unique physical or behavioral characteristics, such as fingerprint, face recognition, or voice recognition, to verify a user's identity. 


### Authorization
Authorization is the process of controlling access to resources based on a user's identity and permissions. It is a crucial aspect of security in web applications. There are several types of authorization methods, including:
- **Role-Based Access Control (RBAC)**: This method assigns users to roles and grants access  to resources based on those roles.
- **Attribute-Based Access Control (ABAC)**: This method grants access to resources based on  attributes of the user, such as their department or job function.
- **Mandatory Access Control (MAC)**: This method grants access to resources based on a set  of rules and permissions.

### Encryption 
Encryption is the process of converting plaintext data into unreadable ciphertext to protect it from unauthorized access. There are several types of encryption methods, including:
- **Symmetric Encryption**: This method uses the same key for both encryption and decryption.
- **Asymmetric Encryption**: This method uses a pair of keys, one for encryption and one for decryption. 

### Secure Code Practices
Secure code practices are a set of guidelines and best practices for writing secure code. There are several types
of secure code practices, including:
- **Input Validation**: This method validates user input to prevent SQL injection and cross-site scripting (XSS) attacks.
- **Error Handling**: This method handles errors in a way that prevents sensitive information from being leaked.
- **Secure Coding Standards**: This method follows a set of guidelines and best practices for writing secure code 


# All About OAuth  
OAuth is an authorization framework that allows users to grant third-party applications limited access to their resources on another service provider's website, without sharing their login credentials. It is a widely used security measure to protect user data.

### Advantages of OAuth
- **Security**: OAuth provides a secure way to access user data without sharing login credentials.  
- **Flexibility**: OAuth allows users to grant different levels of access to different applications.
- **Scalability**: OAuth can handle a large number of users and applications.
### Disadvantages of OAuth  
- **Complexity**: OAuth can be complex to implement, especially for developers who are new to the framework.
- **Dependence on Third-Party Services**: OAuth relies on third-party services to authenticate users.  

### How OAuth Works:
1. Client Application: The application that wants to access the user's resources (e.g., a web or mobile app).
2. Resource Owner: The user who owns the resources (e.g., Salesforce data).
3. Authorization Server: The server that authenticates the user and provides an authorization token (e.g., Salesforce's OAuth server or Google OAuth Server).
4. Resource Server: The server where the resources are hosted (e.g., Salesforce API).

### OAuth Flow in Salesforce:
1. Request Authorization:
    - The client application redirects the user to Salesforce's authorization server with an authorization request.
    - The URL typically includes parameters like client_id, redirect_uri, response_type, and scope.
2. User Login and Authorization:
    - The user logs in to Salesforce and is presented with a consent screen where they can grant or deny the application access to their Salesforce data.
    - If the user grants access, Salesforce's authorization server will redirect the user back to the client application with an authorization code.
3. Exchange Authorization Code for Token:
    - The client application exchanges the authorization code for an access token by sending a request to Salesforce's token endpoint. This request includes the client_id, client_secret, authorization_code, and redirect_uri.
4. Access Salesforce Resources:
    - The client application uses the access token to make authenticated API requests to Salesforce on behalf of the user.
    - The token is included in the request headers as a Bearer token(jwt).
5. Refresh Token (Optional):
    - If the access token expires, the client application can use a refresh token (if provided) to obtain a new access token without requiring the user to reauthorize.
> **Note** : In case refresh token also expires then application should handle it gracefull by having right error and other mechanisn and user should again get the UI to re-authorize themselves inorder to generate new tokens.

## JWT (JSON Web Token)  
JSON Web Token (JWT) is a compact, URL-safe means of representing claims to be transferred between two parties. The token is digitally signed and contains a payload with claims. It is a widely used security measure to protect user data.

### How JWT Works(Stateless Authentication):
1. Client Authentication:
    - The client sends a request to the server with their credentials (e.g., username and password).
    - If authenticated, the server generates a JWT and sends it back to the client.
2. Client Stores JWT:
    - The client stores the JWT (usually in localStorage or a cookie).
3. Authorization:
    - For subsequent requests, the client includes the JWT in the HTTP headers (typically in the Authorization header as a Bearer token).
    - The server verifies the token's signature to ensure that it is valid and then processes the request accordingly.
4. Token Verification:
    - The server checks the signature to ensure the token hasn't been tampered with.
    - It also checks the token's claims, such as expiration time (exp), to ensure it's still valid.
### Advantages of JWT:
- Memory storing is not requried here from server side.
- can be used in serverless architecture.
- Self-contained: JWTs carry all the information needed, which reduces the need to query the database multiple times.
- Secure: If used correctly with proper algorithms, JWTs are secure for transmitting information between parties.
- Stateless: Since JWTs are self-contained, they are particularly useful in stateless authentication scenarios, where no session state is stored on the server.
### Disadvantages of JWT:
- Token Revocation: If a JWT is compromised, it can be difficult to revoke it without affecting other legitimate users who may be using the same token.
- Less secure, as if someone steals the token, then he/she can use the server data on behalf of the original user.
    - Preventions : 
        - Token expiration time should be set to a reasonable time.
        - Revocation Mechanism: Maintain a mechanism to revoke tokens if necessary, such as a blacklist or database of invalidated tokens.
        - Regular Rotation and Expiry: Implement token and session expiry policies to limit the lifespan of stolen credentials.
### Steps to verify a JWT token
1. Decode the JWT(Header,payload,signature)
2. Verify the signature
3. Validate the claims (e.g., expiration time, issuer, audience)
4. Check the token's validity (e.g., not expired, not revoked)
> **NOTE** secret keys which are used to decode the signature are generally stored in environment variable in properties files or in kms or configuration management systems like AWS secret manager, Hashi corp vault etc.


## Working of Stateful Authentication(Session/cookie)
- Lets say there is a server, and a client want to access data from this server.
- Client raises a request to server and to get access it shares it userId and password with server.
- Now server checks the userId and password in the db, and if the credentials are valid then server generates a **sessionId**
- This sessionId is then sent back to the client and saves the session in the memory.
    - Either in server memory
    - Either in in-memory DB like redis

- Now whenever the client wants to access any data from the server, it sends the sessionId along with the request.
- Server checks the sessionId in the db and if it is valid then it grants access to the client 
- If the client closes the browser/ logs out or the session expires then the sessionId is deleted from the db.
- This is the basic working of stateful authentication.

### Advantages of Stateful Authentication
- We can make short sessions like banking websites(10-15mins)
- We can control the sessions or revoke them.

### Disadvantages of statful Authentication
- Scalability, as we are keeping sessions in memory and when we have billions or trillions of users we will have to scale memory also.
- We have to keep the sessions in memory, which is a problem in case of server restart.
- For distributed systems, maintaining session state across multiple servers can be challenging. This often requires shared storage or distributed caching mechanisms.

## Questions and Answers
1. What is the main difference between OAuth and JWT?
- OAuth is an authorization framework that allows clients to access resources on behalf of a user, while JWT is a token-based authentication mechanism that verifies user identity and claims.
2. How do you handle token expiration in JWT?
- You can handle token expiration by checking the 'exp' claim in the JWT payload and refreshing the token when it expires.
3. What's the difference between Tokens and API keys?
- We use API keys and tokens for authentication and authorization. But they serve different purposes and have distinct characteristics.
    - 𝗧𝗼𝗸𝗲𝗻𝘀 (𝗹𝗶𝗸𝗲 𝗝𝗪𝗧 - 𝗝𝗦𝗢𝗡 𝗪𝗲𝗯 𝗧𝗼𝗸𝗲𝗻𝘀): 
        - Carries user context and permissions for authentication and authorization.
        - Encoded with a user ID, permissions, and expiration time, often in JWT format.
        - Critical for user-specific access, like accessing a user's profile data in an e-commerce platform.
        - It is issued by an authentication server after user login and contains user-specific information.
    - 𝗔𝗣𝗜 𝗞𝗲𝘆:
        - Primarily for identifying the application or the consumer making the API call.
        - They are long strings we pass in the header or as a query parameter in the API request.
        - You use API keys when access does not involve user context. For example, accessing a public API or service-to-service communication.
        - They are long-lived and created through the API provider's platform or admin console.  
```
𝗜𝗻 𝘀𝗶𝗺𝗽𝗹𝗲 𝘁𝗲𝗿𝗺𝘀:
-API keys are for identifying applications.
-Tokens are for managing user sessions, permissions, and context. 
```
>**NOTE** : Generally we dont use API keys, Api keys are only used when an auth provider is not available or you want to shape traffic;ie; lets say you habe 10 other services calling your API, and for some reason one of those services has a higher amount of traffic that you dont want to allow everyone who is calling you. API keys allow you to distinguish callers from each other, which allows you to configure specific throttles per caller. **Eg** fixed key in Ameyo

