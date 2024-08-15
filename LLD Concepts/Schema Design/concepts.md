# Schema Design
Schema design is a critical aspect of database management, as it defines how data is organized, stored, and accessed within a database. Proper schema design ensures efficient data retrieval, minimizes redundancy, and supports scalability.  

> Core Concepts : 
- Entities: Represent real-world objects or concepts (e.g., Users, Orders).
- Relationships: Define how entities interact with each other (e.g., one-to-many, many-to-many).
- Indexes are used to speed up the retrieval of records. However, excessive indexing can lead to slower write operations.
- Dividing large tables into smaller, more manageable pieces. Partitioning can be horizontal (rows) or vertical (columns).
- Cardinality : It describes the relationship between two tables in terms of how many rows in one table relate to rows in another table
- Sparse Relationship : A sparse relationship occurs when many rows in a table do not have a corresponding match in another table. In other words, a significant portion of the rows in one table has NULL or missing values in the foreign key column that would normally link to another table.  
*Example* : Suppose you have a Courses table and a Students table where not all students are enrolled in courses. If many students have no courses assigned (CourseID is NULL), the relationship is sparse.
- Dense Relationship : A dense relationship occurs when most or all rows in a table have a corresponding match in another table. In this case, the foreign key column in one table almost always has a non-NULL value, indicating that it frequently or consistently links to another table.  
*Example* : If you have a Orders table and an OrderItems table where every order must have at least one item, then the relationship between Orders and OrderItems would be dense.

## Steps to Design a Database Schema:
1. **Identify Entities**: Determine the key objects or concepts within your application or system.
2. **Define Relationships**: Establish how these entities interact with each other.
3. **Determine Attributes**: Identify the characteristics or properties of each entity.
4. **Consider Data Types**: Choose appropriate data types for each attribute (e.g., integer,string, date).
5. **Plan for Indexing and Partitioning**: Strategically apply indexing and partitioning to optimize performance.
6. **Review and Refine**: Regularly review and refine your schema as your application evolves.

### Note : 
> 1:M ya M:1 relationship mein, tumhe hamesha "1" side wale entity ka ID "M" side wali table mein rakhna hai as a foreign key. Isse database design mein relationship maintain rahega.  
Example :   
- User (id, name, email) - Order (id, user_id, order_date)
- User id is a foreign key in Order table. Isse yeh clear hai ki ek user ne kitne orders kiye hain.

> (Many-to-Many) relationship hota hai, toh us relationship ko properly handle karne ke liye, tumhe dono entities ke liye ek separate mapping table banana chahiye.  
Example : 
- Ek Student multiple Courses le sakta hai, aur ek Course mein multiple Students enroll ho sakte hain.
- Is case mein, tumhe directly Student aur Course tables ko link nahi kar sakte kyunki yeh Many-to-Many relationship hai.
- Tum ek third table banao, jaise StudentCourseMapping, jo Student aur Course ke IDs ko link karega. Is table mein tumhe StudentID aur CourseID dono fields rakhne hain. Yeh table batayega ki kaunsa student kaunsa course le raha hai.

> 1:M ya M:1 Cardinality aur Sparse Relation : Agar tumhara relation sparse hai, toh us relation ko ek alag se class (ya table) mein store karna behtar hoga. Isse tumhara data zyada organized rahega aur unnecessary empty fields se bachoge.

### Problem Statement: Design a schema for online teaching academy.
> Requirements/ UseCase:
- A student can have a name, email, and college.
- Students can log in to the academy.
- Academy can have multiple courses available.
- A student can enroll in any number of courses.
- Each course has a name.
- Each course has course-end exams.
- Every exam has a duration.
- One exam can be a part of multiple courses.
- Every exam has a specific date for a specific course.
- If a student is enrolled in multiple courses, they have to take the exam that number of times.
- Students can attempt an exam once only per course.
- Marks should be stored for every attempt.

> Step 1: Find Different entities with in the requirements.
- Student
- Exam
- Course  
Now, let’s consider some requirements separately to understand new things.
- A student can enroll in any number of courses.  
![image1](/LLD%20Concepts/Schema%20Design/Resources/Screenshot%202024-08-14%20154056.png)
- Every exam has a specific date for a specific course.
This is a relationship between Course and Exam. Relationships can also store attributes. The date is for a particular exam for a particular course. Thus, the date cannot be part of the Exam entity. Exam Date is an attribute of CourseExam Relationship.  
![image2](/LLD%20Concepts/Schema%20Design/Resources/Screenshot%202024-08-14%20194421.png)
- Students can attempt an exam only once per course. Marks should be stored for every attempt.
This is the relation between students and exam_course. Marks have to be stored for each student for each exam for a particular course he/ she gives. Thus, Marks will be an attribute of the Student_ExamCourse relation.  
![image3](/LLD%20Concepts/Schema%20Design/Resources/Screenshot%202024-08-14%20194432.png)

> Step 2: Draw Class Diagrams
Since we have identified all the possible entities, the next step is to draw the class diagram. Though I am not building an actual Class Diagram over here. I am just writing down all the possible classes with attributes in it.
![image4](/LLD%20Concepts/Schema%20Design/Resources/Screenshot%202024-08-14%20194439.png)

> Step 3: Find Relationship and Cardinality
1. Student and Course
```
1 student can opt for Many course.
1 course can be opted for by Many numbers of students.
Thus, M: M cardinality.
This means a separate mapping table for students and course
```
2. Course and Exam
```
1 course can have Many exams
1 exam can be a part of Many courses
M: M cardinality
This means a separate mapping table for exam and course
```
3. CourseExam and Course
```
1 CE can belong to 1 Course
1 Course can have Many CE
M:1 cardinality
```
4. CourseExam and Exam
```
1 CE can have 1 exam
1 Exam can belong to Many CE
M:1 cardinality
```
5. Student_CourseExam and Student
```
1 SEC can belong to 1 student
1 student can have Many SEC
M:1 cardinality
```
6. Student_CourseExam and CourseExam
```
1 SEC can have 1 CE
1 CE can have M SEC
M:1 cardinality
```
![image5](/LLD%20Concepts/Schema%20Design/Resources/Screenshot%202024-08-14%20194447.png)

> Step 4: Design Schema based on Class Diagram and Cardinality.
```
- Table: Students
Columns: id, name, email, password, username, college
- Table: StudentsCourseMapping
Columns: ID, student ID, course ID
- Table: Course
Columns: id, course name
- Table: Exams
Columns: id, exam name, duration
- Table: CourseExamMapping
Columns: id, exam id, course id, date
- Table: StudentExamCourseMapping
Columns: ID, student ID, exam ID, course ID, marks
```
Reference Link : https://akhileshmj.medium.com/lld-3-schema-design-case-study-20aa6fbd124d