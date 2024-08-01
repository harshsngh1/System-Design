# LLD Concepts

## Design Patterns in Golang

Design patterns are reusable solutions to common problems that arise during software design. They provide a proven development paradigm that can be applied to a wide range of situations.

### Creational Design Patterns

Creational design patterns are focused on how objects are created. They abstract the instantiation process and make a system independent of how its objects are created, composed, and represented. 
- Singleton: Ensures that a class has only one instance and provides a global point of access to it.
- Factory Method: Defines an interface for creating an object, but lets subclasses alter the type of objects that will be created.
- Abstract Factory: Provides an interface for creating families of related or dependent objects without specifying their concrete classes.
- Builder: Separates the construction of a complex object from its representation so that the same construction process can create different representations.
- Prototype: Specifies the kinds of objects to create using a prototypical instance, and creates new objects by copying this prototype.

## Singleton Design Pattern
This pattern is used when only a single instance of the struct should exist. This single instance is called a singleton object. Some of the cases where the singleton object is applicable:
- DB instance – we only want to create only one instance of DB object and that instance will be used throughout the application. 
- Logger instance – again only one instance of the logger should be created and it should be used throughout the application.
- Configuration instance – we only want to create one instance of the configuration object and that instance will be
used throughout the application.

### Factory Design Pattern
Factory design pattern is a creational design pattern and it is also one of the most commonly used pattern. This pattern provides a way to hide the creation logic of the instances being created.
- It provides a global point of access to the objects.
- It provides a way to encapsulate the creation logic of the objects.
- It provides a way to decouple the client code from the creation logic of the objects.
- It provides a way to create objects without exposing the underlying logic to the client code.
- It provides a way to create objects that have complex initializations.
The client only interacts with a factory struct and tells the kind of instances that needs to be created. The factory class interacts with the corresponding concrete structs and returns the correct instance back.
https://golangbyexample.com/golang-factory-design-pattern/
