package kata

// Codewars Link: https://www.codewars.com/kata/5541f58a944b85ce6d00006a/train/go

func ProductFib(prod uint64) [3]uint64 {
	// Initialize first two Fibonacci numbers
	var a, b uint64 = 0, 1

	for a * b < prod {
		a, b = b, a + b
	}

	var found uint64

	if a * b == prod {
		found = 1
	}

	return [3]uint64{a, b, found}
}
