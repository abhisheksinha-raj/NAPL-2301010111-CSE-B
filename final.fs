
open System

// (a) Reverse a string
let reverse (s: string) : string =
    new string(Array.rev (s.ToCharArray()))


open System

// (a) Reverse a string
let reverse (s: string) : string =
    new string(Array.rev (s.ToCharArray()))

// Check palindrome using reverse
let isPalindrome (s: string) : bool =
    s = reverse s

// (b) Transform string using pattern matching and guards
let transform (s: string) =
    match s with
    | x when Seq.forall Char.IsLetter x ->
        x.ToUpper()
    | x when Seq.forall Char.IsDigit x ->
        x + x
    | _ -> s

// (c) Test reverse and palindrome
printfn "Reverse of level: %s" (reverse "level")
printfn "Is level palindrome? %b" (isPalindrome "level")

printfn "Reverse of hello: %s" (reverse "hello")
printfn "Is hello palindrome? %b" (isPalindrome "hello")

// Test transform
printfn "\nTransform abc: %s" (transform "abc")
printfn "Transform 123: %s" (transform "123")
printfn "Transform a1b: %s" (transform "a1b")
