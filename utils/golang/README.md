# Utils

Small Go utilities used in Advent of Code tasks.

## combinatorics

### VariationsWithRepetition

```go
combinatorics.VariationsWithRepetition([]string{"a", "b"}, 2, []string{})
// `[][]string{{"a", "a"}, {"a", "b"}, {"b", "a"}, {"b", "b"}}`
```

Returns every length-2 sequence from the input, with repetition allowed.

------------------------------------------------------------------------------------------------------------

## lineReader

### ReadStringsFromFile

```go
lineReader.ReadStringsFromFile("input.txt")
// `[]string{"first", "second"}`
```

Reads a file and returns its lines as strings.

### ReadIntsFromFile

```go
lineReader.ReadIntsFromFile("input.txt")
// `[]int{1, 2}`
```

Reads integers from a file and returns them as a slice.

------------------------------------------------------------------------------------------------------------

## mapReader

### ReadFromFile

```go
mapReader.ReadFromFile("input.txt", ":")
// `map[string]string{"key": "value"}`
```

Splits each file line by the separator and returns the key/value pairs as a map.

------------------------------------------------------------------------------------------------------------

## simpleFuncs

### RemoveIndexFromSliceAndReturnString

```go
simpleFuncs.RemoveIndexFromSliceAndReturnString([]string{"a", "b", "c"}, 1)
// `"a c"`
```

Removes the value at the specified index and joins the remaining strings with spaces.

### IntAbs

```go
simpleFuncs.IntAbs(-5)
// `5`
```

Returns the absolute value of an integer.

### IntSubtractionAbs

```go
simpleFuncs.IntSubtractionAbs(3, 5)
// `2`
```

Returns the absolute difference between two integers.

### SortMapByValuesAndReturnSortedKeys

```go
simpleFuncs.SortMapByValuesAndReturnSortedKeys(map[int]int{1: 10, 2: 50, 3: 30})
// `[]int{2, 3, 1}`
```

Returns the map's keys sorted by their values in descending order.
