package main

import (
	"fmt"
	"unsafe"
)

func main() {

	// Variable declaration, initialization, data types, and scope

	/*
	* Int Data Types in Go
	* 1. int
	* 2. int8
	* 3. int16
	* 4. int32
	* 5. int64
	 */

	// int ( platform dependent signed integer data type) it's size depends on the OS (Operating System) architecture (32 or 64 bit)

	// int means it can store values from -2147483648 to 2147483647 on a 32-bit system and from -9223372036854775808 to 9223372036854775807 on a 64-bit system
	var x int = 42
	fmt.Println("Value of x:", x)
	fmt.Println("Type of x:", fmt.Sprintf("%T", x))
	fmt.Println("Size of x in bits:", 32<<(^uint(0)>>63)) // 32 or 64 based on architecture
	fmt.Println()

	// int8, int16, int32, int64 ( fixed size signed integers data types) it's size not depends on the OS (Operating System) architecture (32 or 64 bit)

	// int8 means it can store values from -128 to 127
	var y int8 = 127
	fmt.Println("Value of y:", y)
	fmt.Println("Type of y:", fmt.Sprintf("%T", y))
	fmt.Println("Size of y in bits:", 8)
	fmt.Println()

	// int16 means it can store values from -32768 to 32767
	var z int16 = 32767
	fmt.Println("Value of z:", z)
	fmt.Println("Type of z:", fmt.Sprintf("%T", z))
	fmt.Println("Size of z in bits:", 16)
	fmt.Println()

	// int32 means it can store values from -2147483648 to 2147483647
	var i int32 = 2147483647
	fmt.Println("Value of i:", i)
	fmt.Println("Type of i:", fmt.Sprintf("%T", i))
	fmt.Println("Size of i in bits:", 32)
	fmt.Println()

	// int64 means it can store values from -9223372036854775808 to 9223372036854775807
	var j int64 = 9223372036854775807
	fmt.Println("Value of j:", j)
	fmt.Println("Type of j:", fmt.Sprintf("%T", j))
	fmt.Println("Size of j in bits:", 64)
	fmt.Println()

	/*
	* uInt Data Types in Go
	* 1. uint
	* 2. uint8
	* 3. uint16
	* 4. uint32
	* 5. uint64
	 */

	// uint ( platform dependent unsigned integer data type) it's size depends on the OS (Operating System) architecture (32 or 64 bit)

	// uint means it can store values from 0 to 4294967295 on a 32-bit system and from 0 to 18446744073709551615 on a 64-bit system

	var a uint = 42
	fmt.Println("Value of a:", a)
	fmt.Println("Type of a:", fmt.Sprintf("%T", a))
	fmt.Println("Size of a in bits:", 32<<(^uint(0)>>63))
	fmt.Println()

	// uint8, uint16, uint32, uint64 ( fixed size unsigned integers data types) it's size not depends on the OS (Operating System) architecture (32 or 64 bit)

	// uint8 means it can store values from 0 to 255
	var b uint8 = 255
	fmt.Println("Value of b:", b)
	fmt.Println("Type of b:", fmt.Sprintf("%T", b))
	fmt.Println("Size of b in bits:", 8)
	fmt.Println()

	// uint16 means it can store values from 0 to 65535
	var c uint16 = 65535
	fmt.Println("Value of c:", c)
	fmt.Println("Type of c:", fmt.Sprintf("%T", c))
	fmt.Println("Size of c in bits:", 16)
	fmt.Println()

	// uint32 means it can store values from 0 to 4294967295
	var d uint32 = 4294967295
	fmt.Println("Value of d:", d)
	fmt.Println("Type of d:", fmt.Sprintf("%T", d))
	fmt.Println("Size of d in bits:", 32)
	fmt.Println()

	// uint64 means it can store values from 0 to 18446744073709551615
	var e uint64 = 18446744073709551615
	fmt.Println("Value of e:", e)
	fmt.Println("Type of e:", fmt.Sprintf("%T", e))
	fmt.Println("Size of e in bits:", 64)
	fmt.Println()

	/*
	* Float Data Types in Go
	* 1. float32 ( 32 bit IEEE 754 floating point number)
	* 2. float64 ( 64 bit IEEE 754 floating point number)
	* IEEE 754 is a technical standard for floating-point computation which is established by the Institute of Electrical and Electronics Engineers (IEEE).
	 */

	// float32 means it can store values from approximately 1.5 x 10^-45 to 3.4 x 10^38 with a precision of about 7 decimal digits
	var f float32 = 3.4028235e+38
	fmt.Println("Value of f:", f)
	fmt.Println("Type of f:", fmt.Sprintf("%T", f))
	fmt.Println("Size of f in bits:", 32)
	fmt.Println()

	// float64 means it can store values from approximately 5.0 x 10^-324 to 1.7 x 10^308 with a precision of about 15 decimal digits.
	var g float64 = 1.7976931348623157e+308
	fmt.Println("Value of g:", g)
	fmt.Println("Type of g:", fmt.Sprintf("%T", g))
	fmt.Println("Size of g in bits:", 64)
	fmt.Println()

	// Other Data Types in Go
	// 1. string

	var str string = "Hello, Go!"
	fmt.Println("Value of str:", str)
	fmt.Println("Type of str:", fmt.Sprintf("%T", str))
	fmt.Println("Size of str in bytes:", len(str)) // length in bytes
	fmt.Println()

	// 2. bool

	var isTrue bool = true
	fmt.Println("Value of isTrue:", isTrue)
	fmt.Println("Type of isTrue:", fmt.Sprintf("%T", isTrue))
	fmt.Println("Size of isTrue in bytes:", 1) // bool is typically 1 byte
	fmt.Println()

	// 3. byte ( alias for uint8)

	var byteValue byte = 255
	fmt.Println("Value of byteValue:", byteValue)
	fmt.Println("Type of byteValue:", fmt.Sprintf("%T", byteValue))
	fmt.Println("Size of byteValue in bits:", 8)
	fmt.Println()

	// 4. rune ( alias for int32, represents a Unicode code point)

	var runeValue rune = 'A' // Unicode code point for 'A' is 65
	fmt.Println("Value of runeValue:", runeValue)
	fmt.Println("Type of runeValue:", fmt.Sprintf("%T", runeValue))
	fmt.Println("Size of runeValue in bits:", 32)
	fmt.Println()

	// 5. complex64 ( complex number with float32 real and imaginary parts)

	var complexValue complex64 = 1 + 2i
	fmt.Println("Value of complexValue:", complexValue)
	fmt.Println("Type of complexValue:", fmt.Sprintf("%T", complexValue))
	fmt.Println("Size of complexValue in bits:", 64) // 32 bits for real and 32 bits for imaginary
	fmt.Println()

	// 6. complex128 ( complex number with float64 real and imaginary parts)
	var complexValue128 complex128 = 1 + 2i
	fmt.Println("Value of complexValue128:", complexValue128)
	fmt.Println("Type of complexValue128:", fmt.Sprintf("%T", complexValue128))
	fmt.Println("Size of complexValue128 in bits:", 128) // 64 bits for real and 64 bits for imaginary
	fmt.Println()

	// 7. array

	var arr [5]int = [5]int{1, 2, 3, 4, 5}
	fmt.Println("Value of arr:", arr)
	fmt.Println("Type of arr:", fmt.Sprintf("%T", arr))
	fmt.Println("Size of arr in bytes:", len(arr)*4) // assuming int is 4 bytes
	fmt.Println()
	// Note: The size calculation for the array assumes that the int type is 4 bytes. This may vary based on the architecture (32-bit or 64-bit).

	// 8. slice

	var slice []int = []int{1, 2, 3, 4, 5}
	fmt.Println("Value of slice:", slice)
	fmt.Println("Type of slice:", fmt.Sprintf("%T", slice))
	fmt.Println("Size of slice in bytes:", len(slice)*4) // assuming int is 4 bytes
	fmt.Println()
	// Note: The size calculation for the slice assumes that the int type is 4 bytes. This may vary based on the architecture (32-bit or 64-bit).

	// 9. map

	var myMap map[string]int = map[string]int{"one": 1, "two": 2, "three": 3}
	fmt.Println("Value of myMap:", myMap)
	fmt.Println("Type of myMap:", fmt.Sprintf("%T", myMap))
	fmt.Println("Size of myMap in bytes:", len(myMap)*(len("three")+4)) // assuming int is 4 bytes and average key length is length of "three"
	fmt.Println()
	// Note: The size calculation for the map is a rough estimate and assumes that the int type is 4 bytes. This may vary based on the architecture (32-bit or 64-bit

	// 10. struct

	type Person struct {
		Name string
		Age  int
	}
	var person Person = Person{Name: "Alice", Age: 30}
	fmt.Println("Value of person:", person)
	fmt.Println("Type of person:", fmt.Sprintf("%T", person))
	fmt.Println("Size of person in bytes:", len(person.Name)+4) // assuming int is 4 bytes
	fmt.Println()
	// Note: The size calculation for the struct assumes that the int type is 4 bytes. This may vary based on the architecture (32-bit or 64-bit).

	// 11. pointer

	var p *int = &x
	fmt.Println("Value of p (address of x):", p)
	fmt.Println("Type of p:", fmt.Sprintf("%T", p))
	fmt.Println("Size of p in bytes:", 4) // assuming pointer is 4 bytes
	fmt.Println()
	// Note: The size calculation for the pointer assumes that the pointer type is 4 bytes. This may vary based on the architecture (32-bit or 64-bit).

	// 12. function

	var add func(int, int) int = func(a int, b int) int {
		return a + b
	}
	fmt.Println("Value of add (function):", add(2, 3))
	fmt.Println("Type of add:", fmt.Sprintf("%T", add))
	fmt.Println("Size of add in bytes:", 4) // assuming function pointer is 4 bytes
	fmt.Println()

	// 13. interface

	var reader interface{} = "I am an interface"
	fmt.Println("Value of reader:", reader)
	fmt.Println("Type of reader:", fmt.Sprintf("%T", reader))
	fmt.Println("Size of reader in bytes:", 16) // interface is typically 16 bytes
	fmt.Println()

	// 14. channel

	var ch chan int = make(chan int)
	fmt.Println("Value of ch (channel):", ch)
	fmt.Println("Type of ch:", fmt.Sprintf("%T", ch))
	fmt.Println("Size of ch in bytes:", 4) // assuming channel pointer is 4 bytes
	fmt.Println()

	// 15. nil ( zero value for pointers, interfaces, maps, slices, channels, and function types)

	var n interface{} = nil
	fmt.Println("Value of n:", n)
	fmt.Println("Type of n:", fmt.Sprintf("%T", n))
	fmt.Println("Size of n in bytes:", 0) // nil has no size
	fmt.Println()

	// 16. error ( built-in interface type for error handling)

	var err error = fmt.Errorf("this is an error")
	fmt.Println("Value of err:", err)
	fmt.Println("Type of err:", fmt.Sprintf("%T", err))
	fmt.Println("Size of err in bytes:", 16) // interface is typically 16 bytes
	fmt.Println()

	// 17. uintptr ( unsigned integer type large enough to hold the bit pattern of any pointer)

	var up uintptr = uintptr(unsafe.Pointer(&x))
	fmt.Println("Value of up (uintptr):", up)
	fmt.Println("Type of up:", fmt.Sprintf("%T", up))
	fmt.Println("Size of up in bits:", 32<<(^uint(0)>>63)) // 32 or 64 based on architecture
	fmt.Println()
	// Note: To use unsafe.Pointer, you need to import the "unsafe" package. However, using the unsafe package is generally discouraged unless absolutely necessary, as it can lead to non-portable and unsafe code.

	// 18. unsafe.Pointer ( special pointer type that can hold any pointer value and is used for low-level programming)

	var uptr unsafe.Pointer = unsafe.Pointer(&x)
	fmt.Println("Value of uptr (unsafe.Pointer):", uptr)
	fmt.Println("Type of uptr:", fmt.Sprintf("%T", uptr))
	fmt.Println("Size of uptr in bytes:", 4) // assuming pointer is 4
	fmt.Println()

	// 19. any ( alias for interface{}, represents any type)

	var anyValue any = "I can be any type"
	fmt.Println("Value of anyValue:", anyValue)
	fmt.Println("Type of anyValue:", fmt.Sprintf("%T", anyValue))
	fmt.Println("Size of anyValue in bytes:", 16) // interface is typically 16 bytes
	fmt.Println()

	// 20. interface{} ( empty interface, can hold values of any type)

	var emptyInterface interface{} = 42
	fmt.Println("Value of emptyInterface:", emptyInterface)
	fmt.Println("Type of emptyInterface:", fmt.Sprintf("%T", emptyInterface))
	fmt.Println("Size of emptyInterface in bytes:", 16) // interface is typically 16 bytes
	fmt.Println()

	/*
	* Variable Declaration and Initialization
	* 1. var keyword
	* 2. Short Variable Declaration (:=)
	* 3. Multiple Variable Declaration
	* 4. Constants
	 */

	var name string = "Alice"
	var age int = 30
	var height float64 = 5.7
	var isStudent bool = false

	// Short variable declaration
	country := "USA"
	city := "New York"

	// Multiple variable declaration
	var (
		job    string = "Engineer"
		salary int    = 70000
	)

	// Print variables
	fmt.Println("Name:", name)
	fmt.Println("Age:", age)
	fmt.Println("Height:", height)
	fmt.Println("Is Student:", isStudent)
	fmt.Println("Country:", country)
	fmt.Println("City:", city)
	fmt.Println("Job:", job)
	fmt.Println("Salary:", salary)
}
