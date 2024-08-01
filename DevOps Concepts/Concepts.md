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



