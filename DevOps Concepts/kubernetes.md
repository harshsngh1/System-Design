# All About Kubernetes
Kubernetes is an open-source container orchestration platform that automates the deployment, scaling, and management of containerized applications.
Some key features of Kubernetes include:
- Automated Rollouts and Rollbacks: It ensures your application is always in the desired state, and can automatically roll out updates or roll back in case of failures.
- Self-Healing: If a container fails or becomes unresponsive, Kubernetes automatically restarts or replaces it.
- Horizontal Scaling: It can easily scale applications up or down based on demand, ensuring optimal resource usage.
- Service Discovery and Load Balancing: It provides built-in networking capabilities like service discovery, load balancing, and communication between services.
- Storage Orchestration: Kubernetes can mount and manage different types of storage systems, both local and cloud-based.

## Kubernetes Architecture
Kubernetes has a master-worker architecture, which is divided into two main components: the Control Plane and the Worker Nodes.
1. Control Plane: The control plane is responsible for managing the overall cluster and making global decisions. It consists of several key components:
    - API Server: Acts as the front-end for the Kubernetes control plane. All administrative tasks and communications with the cluster happen through the API server.
        - **When is it used?**
            - Every time you interact with Kubernetes, whether via the kubectl command or any other tool (like a UI dashboard), the API Server is the central point of communication. It exposes REST APIs that developers and cluster admins use to manage the cluster.
        - **Example in real life:**
            - When you create a new pod using kubectl apply -f pod.yaml, the request goes to the API Server.
            - If a monitoring tool or a Continuous Delivery (CD) pipeline is deploying applications, it communicates with the API Server to send deployment instructions.
            - **Kubelet also connects with API server to communicate and manage worker nodes**
    - etcd: A distributed key-value store that holds all the cluster's configuration and state data. It is the "source of truth" for the cluster.
        - **When is it used?**
            - etcd stores the cluster state persistently. Whenever a change happens (e.g., creating a new pod, scaling up/down services), that change is written to etcd. This ensures that if the cluster restarts, it knows what the last desired state was.
        - **Example in real life:**
            - When you scale a deployment from 3 replicas to 5 using kubectl scale deployment, the desired number of replicas is written to etcd
            - In case of a node failure, etcd retains the current state of the cluster, which helps the control plane restore the cluster's state.
    - Scheduler: Responsible for placing (scheduling) pods on appropriate worker nodes based on resource availability and requirements.
        - **When is it used?**
            - The Scheduler decides which node a new pod should run on based on available resources and constraints (like CPU, memory, and affinity/anti-affinity rules).
        - **Example in real life:**
            - You create a new pod, and the scheduler checks which nodes have enough resources to accommodate that pod. If Node 1 has high CPU usage but Node 2 has more free resources, it will schedule the pod on Node 2.
    - Controller Manager: Runs various controllers that handle tasks like node failures, pod replication, and job management. It ensures that the desired state of the cluster is maintained.
        - **When is it used?**
            - The Controller Manager runs various controllers (like the Node Controller, Replication Controller, Endpoints Controller, etc.) to ensure the cluster remains in the desired state.
        - **Example in real life:**
            - Replication Controller: You want to maintain 3 replicas of a pod. If one pod crashes, the controller manager detects this and automatically creates a new pod to maintain the replica count.
            - Node Controller: If a node goes down, it marks the node as "unavailable" and ensures pods on that node are rescheduled elsewhere
2. Worker Nodes:
    - Kubelet: This is an agent that runs on each worker node and communicates with the control plane. It ensures that containers are running in the pods as instructed.
        - **When is it used?**
            - The Kubelet is the main agent running on each worker node. It listens to instructions from the API Server and makes sure containers are running in the correct state. If a container dies, Kubelet restarts it.
        - **Example in real life:**
            - After the scheduler assigns a pod to a node, the Kubelet pulls the container image, starts the container, and continuously monitors it
            - If you define a health check for a pod, and the health check fails, Kubelet will restart the pod.
    - Kube-proxy: Handles network communication and load balancing for services within the cluster. It manages the routing of traffic between different services and pods.
        - **When is it used?**
            - The Kube-proxy manages networking on each worker node. It handles routing traffic to the correct pod across the network using service discovery and load balancing.
        - **Example in real life:**
            - When a user sends a request to your application, Kube-proxy ensures the request is forwarded to the correct pod running your service, even if the pod is on a different node.
            - If there are multiple replicas of a pod, Kube-proxy balances the incoming requests across them to distribute the load.
    - Container Runtime: The software responsible for running the containers. Common runtimes are Docker, containerd, or CRI-O.
        - **When is it used?**
            - The container runtime (like Docker, containerd, or CRI-O) is responsible for pulling container images, starting and stopping containers, and managing containerized processes.
        - **Example in real life:**
            - When you deploy a pod, the container runtime downloads the required image (if it's not already cached) and starts the container.
            - If your container stops unexpectedly, Kubelet will instruct the container runtime to restart it.
### How these components work together in real life:
1. Deployment: You submit a deployment file to the API Server. The API Server registers the request in etcd. The Scheduler assigns the pod to a node, and the Kubelet on that node uses the container runtime to start the pod's containers. The Kube-proxy routes incoming traffic to the pod.
2. Scaling: When you scale a deployment, the Controller Manager ensures the desired number of replicas are running. It interacts with the Scheduler to allocate resources for new pods and instructs Kubelets on the relevant worker nodes to start the containers.
3. Fault Tolerance: If a node crashes, the Node Controller detects this, and the Controller Manager ensures the pods on that node are rescheduled to other nodes using the Scheduler. The Kubelet on the new nodes will then spin up the pods using the container runtime.


# Kubernetes Commands
- Kubectl get pods -n `namespace` -> checking pods in a particular namespace or it will be default namespace
- Kubectl get svc -n `namespace` -> checking services in a particular namespace
- Kubectl get deployments -n `namespace` -> checking deployments in a particular namespace
- Kubectl get nodes -> checking nodes in the cluster
- Kubectl get pods -o wide -> checking pods with more details
- Kubectl describe pod `pod-name` -> checking detailed information about a pod
- Kubectl logs `pod-name` -> checking logs of a pod
- Kubectl exec -it `pod-name` -- `command` -> executing a command inside a container of a pod
- Kubectl port-forward `pod-name` `local-port`:`container-port` -> forwarding a port from the local machine to a pod
- kubectl expose deployment my-app --type=LoadBalancer --port=80 -> to expose a deployment as a service, making it accessible from outside the cluster.
- Kubectl apply -f `file-name` -> applying a configuration file to the cluster
- Kubectl delete `resource-type` `resource-name` -> deleting a resource from the cluster
- Kubectl rollout status deployment `deployment-name` -> checking the status of a deployment rollout
- Kubectl rollout undo deployment `deployment-name` -> undoing the last rollout of a deployment
- Kubectl config view -> viewing the current configuration of the cluster
