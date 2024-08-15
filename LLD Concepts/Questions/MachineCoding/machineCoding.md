# Machine Coding Concepts

## Points to Note
- The entity classes (or models) should ideally reside in a ‘models’ folder. A model should only contain the properties of the entity, a constructor, getters, and setters for the properties. There should not be any business logic in any model.
- The classes that interact with different models and contain the core logic of the solution. They are generally called services and are kept in the ‘services’ folder.
