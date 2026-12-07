package main

import "fmt"

func main() {
    var n int

    fmt.Println("Enter the number of elements:")
    fmt.Scan(&n)

    if n <= 0 {
        fmt.Println("Invalid size")
        return
    }

    arr := make([]int, n)

    fmt.Println("Enter", n, "integers:")
    for i := 0; i < n; i++ {
        fmt.Scan(&arr[i])
    }

    // Print the slice
    fmt.Println("Slice:", arr)

    // Find largest and smallest
    largest := arr[0]
    smallest := arr[0]

    for i := 1; i < n; i++ {
        if arr[i] > largest {
            largest = arr[i]
        }

        if arr[i] < smallest {
            smallest = arr[i]
        }
    }

    fmt.Println("Largest element:", largest)
    fmt.Println("Smallest element:", smallest)

    // Count frequency using map
    freq := make(map[int]int)

    for i := 0; i < n; i++ {
        freq[arr[i]]++
    }

    fmt.Println("Element frequencies:")
    for key, value := range freq {
        fmt.Println(key, "occurs", value, "times")
    }

    // Delete element at given index
    var index int

    fmt.Println("Enter index to delete:")
    fmt.Scan(&index)

    if index < 0 || index >= len(arr) {
        fmt.Println("Invalid index")
    } else {
        arr = append(arr[:index], arr[index+1:]...)
        fmt.Println("Updated slice:", arr)
    }
}