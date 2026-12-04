
let numbers = [10; 20; 30; 40; 50; 60]

// (a) Double every number using List.map
let doubled = List.map (fun x -> x * 2) numbers
printfn "Doubled numbers: %A" doubled

// Keep even numbers using List.filter
let evenNumbers = List.filter (fun x -> x % 2 = 0) numbers
printfn "Even numbers: %A" evenNumbers

// (b) Find sum using List.fold
let sum = List.fold (fun acc x -> acc + x) 0 numbers
printfn "Sum: %d" sum

// (c) Curried function
let multiply x y = x * y

let triple = multiply 3
let result = List.map triple [1; 2; 3]
printfn "Tripled numbers: %A" result

// (d) Keep odd numbers and square them using pipe operator
let oddSquares =
    numbers
    |> List.filter (fun x -> x % 2 <> 0)
    |> List.map (fun x -> x * x)

printfn "Odd numbers squared: %A" oddSquares
