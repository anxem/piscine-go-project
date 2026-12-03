package piscine

func FindNextPrime(nb int) int {
	if nb < 2 { // Prime numbers start from 2
		nb = 2
	}

	for {
		isPrime := true // Assume nb is prime until proven otherwise

		if nb > 3 { // Check only if greater than 3 (since 2 and 3 are primes)
			if nb%2 == 0 || nb%3 == 0 { // Exclude multiples of 2 and 3 quickly
				isPrime = false
			} else {
				// Use the 6k ± 1 optimization
				// All primes > 3 are of the form 6k ± 1
				for i := 5; i*i <= nb; i += 6 {
					if nb%i == 0 || nb%(i+2) == 0 { // If divisible, not prime
						isPrime = false
						break
					}
				}
			}
		}

		if isPrime { // If still prime after checks
			return nb // Return the first prime ≥ nb
		}

		nb++ // Otherwise, try the next number
	}
}
