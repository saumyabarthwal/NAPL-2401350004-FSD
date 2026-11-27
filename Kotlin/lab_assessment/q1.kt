
data class Student(
    val name: String,
    val age: Int,
    val course: String?,
    val marks: Int
)

fun main() {

   
    val students = listOf(
        Student("Saumya", 21, "Java", 99),
        Student("Manju", 20, "Kotlin", 77),
        Student("Rashi", 22, "Go", 89),
        Student("Bhavii", 19, null, 64),
        Student("Parneet", 20, "Java", 77),
        Student("Vansh", 19,"Fhsarp", 35)
    )


   
    val names = students.map { it.name }
    println("Student Names: $names")


   
    val totalMarks = students.map { it.marks }.reduce { a, b -> a + b }
    println("Total Marks: $totalMarks")

    val toppers = students.filter { it.marks > 78 }
    println("Toppers: ${toppers.map { it.name }}")

    
    val groups = students.groupBy { it.course ?: "Not Registered" }
    println("Students by Course: $groups")

    
    fun Student.isPassed(): Boolean {
        return marks >= 45
    }
    

   
    fun Student.displayDetails(): String {
        return "Name: $name, Course: ${course ?: "Not Registered"}, Marks: $marks"
    }

    println("\nStudent Details:")
    students.forEach {
        println(it.displayDetails())
        println("Passed: ${it.isPassed()}")
    }

    

    val report = buildString {
        appendLine("Course Report-->> ")
        appendLine("Total Students: ${students.size}")
        appendLine("Total Marks: $totalMarks")
        appendLine("Average Marks: ${totalMarks / students.size}")
        appendLine("Topper: ${toppers.maxByOrNull { it.marks }?.name}")
    }

    println("\n$report")
}