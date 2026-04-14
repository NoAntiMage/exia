package arrayx

type FilterFunc[T any] func(T) bool

func ArrayFilter[T any](arr []T, fns ...FilterFunc[T]) (res []T) {
	var r int
	var w int

LOOP:
	for r = 0; r < len(arr); r++ {
		for _, fn := range fns {
			if fn(arr[r]) {
				continue LOOP
			}
		}
		arr[w] = arr[r]
		w += 1
	}
	return arr[:w]
}
