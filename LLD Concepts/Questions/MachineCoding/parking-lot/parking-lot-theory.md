# Creating a parking lot

We start with a very rough idea/diagram in our mind.
- Vehicle came to a parking-lot
- it came to entrance door and there a ticket was generated
- Vehicle went to parking spot and parked
- After some time vehicle came out of parking spot and went to exit door
- At exit door, the ticket was checked and payment was made and then vehicle went out

Now we will try to identify the object
- Vehicle
- Entrance
- Ticket
- Parking spot
- Exit
- Payment

Now we slowly go in details and ask for requirements from the interviewer
- Vechicle?
    - What type of vehicle?
    - vehicle number
    - vehicle type(2 wheeler or 4 wheeler, etc)
- Parking spot can be of multiple types
    - two wheeler
    - 4 wheeler and so on
- Payment?
    - will it be a hourly payment or minute based charge?
    - for now we will take mix
- currently we are taking only single parking floor


Going in more details
- Ticket
    - entry time
    - pakingspot
- EntryGATE
    - find the available parking spot, if there is parking spot then we cannot let vehicle enter
    - update parking space
    - generate ticket
- Parking Spot
    - parking spot id
    - isEmpty
    - vehicle standing here
    - price of parking spot
    - type of parking spot
- Exit
    - cost calculation
    - paymnet
    - update parking spot

Follow up questions can be asked or complexities can also be increases like
- at entrance give the vehicle nearest parking spot to entrance

> Two approaches to solve the problem : 
- Top-down approach
    - This approach is like building from top, like first creating enterance then ticket then parking spot and going further.
- Bottom-Top approch
    - creating all the gradular things like first creating the parking spot and then thinking where will be used and creating its upper class and going up.