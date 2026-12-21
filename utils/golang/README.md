# Utils

Small Go utilities used in Advent of Code tasks.

## combinatorics

### VariationsWithRepetition

```go
combinatorics.VariationsWithRepetition([]string{"a", "b"}, 2, []string{})
// `[][]string{{"a", "a"}, {"a", "b"}, {"b", "a"}, {"b", "b"}}`
```

Returns every length-2 sequence from the input, with repetition allowed.

### VariationsStringWithRepetition

```go
combinatorics.VariationsStringWithRepetition([]string{"a", "b"}, 2, []string{})
// `[]string{"aa", "ab", "ba", "bb"}`
```

Returns every length-2 string formed from the input, with repetition allowed.

### VariationsStringWithoutRepetition

```go
combinatorics.VariationsStringWithoutRepetition([]string{"a", "b", "c"}, 2)
// `[]string{"ab", "ac", "ba", "bc", "ca", "cb"}`
```

Returns every length-2 string formed from distinct input elements, without repetition.

### Combinations

```go
combinatorics.Combinations([]string{"a", "b", "c"}, 2)
// `[][]string{{"a", "b"}, {"a", "c"}, {"b", "c"}}`
```

Returns every length-k combination of the input without repetition.

------------------------------------------------------------------------------------------------------------

## geometric

### IsAxisSquare

```go
geometric.IsAxisSquare([2]int{0, 0}, [2]int{0, 1}, [2]int{1, 0}, [2]int{1, 1})
// `true`
```

Returns whether the four points form an axis-aligned square.

### IsAxisOrRotatedSquare

```go
geometric.IsAxisOrRotatedSquare([2]int{0, 4}, [2]int{2, 0}, [2]int{4, 6}, [2]int{6, 2})
// `true`
```

Returns whether the four points form a square, including a rotated square.

------------------------------------------------------------------------------------------------------------

## graphs

### BfsWithDistances

```go
graphs.BfsWithDistances(map[string][]string{
	"A": {"B", "C"},
	"B": {"A", "D", "E"},
	"C": {"A", "F"},
	"D": {"B"},
	"E": {"B", "F"},
	"F": {"C", "E", "G"},
	"G": {"F"},
}, "A")
// `map[int][]string{0: {"A"}, 1: {"B", "C"}, 2: {"D", "E", "F"}, 3: {"G"}}`
```

Groups reachable vertices by their shortest distance from the start vertex, measured in edges.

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

### SortMapByValuesAndReturnSortedIntKeys

```go
simpleFuncs.SortMapByValuesAndReturnSortedIntKeys(map[int]int{1: 10, 2: 50, 3: 30})
// `[]int{2, 3, 1}`
```

Returns the map's int keys sorted by their values in descending order.

### SortMapByValuesAndReturnSortedStringKeys

```go
simpleFuncs.SortMapByValuesAndReturnSortedStringKeys(map[string]int{"a": 10, "b": 50, "c": 30})
// `[]string{"b", "c", "a"}`
```

Returns the map's string keys sorted by their values in descending order.
