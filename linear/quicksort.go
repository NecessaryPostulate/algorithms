package linear

type ordered interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64 | ~string
}

func QuickSort[S ~[]E, E ordered](array S) {
	sortSubset(array, 0, len(array))
}

func sortSubset[S ~[]E, E ordered](array S, start, end int) {
	if end-start < 2 {
		return
	}

	pivot := partition(array, start, end)
	sortSubset(array, start, pivot)
	sortSubset(array, pivot+1, end)
}

func partition[S ~[]E, E ordered](array S, start, end int) int {
	pivotIndex := end - 1
	pivotValue := array[pivotIndex]
	storeIndex := start

	for i := start; i < pivotIndex; i++ {
		if array[i] <= pivotValue {
			array[storeIndex], array[i] = array[i], array[storeIndex]
			storeIndex++
		}
	}

	array[storeIndex], array[pivotIndex] = array[pivotIndex], array[storeIndex]

	return storeIndex
}
