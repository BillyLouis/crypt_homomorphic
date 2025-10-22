/*

package main

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

// -- Paillier struct to hold public and private keys
type Paillier struct {
	PublicKey  *PublicKey
	PrivateKey *PrivateKey
}

// -- PublicKey struct
type PublicKey struct {
	N *big.Int
}

// -- PrivateKey struct
type PrivateKey struct {
	Lambda *big.Int
	PublicKey
}

// -- NewPaillier generates a new Paillier key pair
func NewPaillier() (*Paillier, error) {
	p, err := rand.Prime(rand.Reader, 1024)
	if err != nil {
		return nil, err
	}
	q, err := rand.Prime(rand.Reader, 1024)
	if err != nil {
		return nil, err
	}
	fmt.Println("Pallier Pair [p,q]")
	fmt.Print("p:")
	fmt.Println(p)
	fmt.Println("")
	fmt.Print("q:")
	fmt.Println(q)
	fmt.Println(" ")

	n := new(big.Int).Mul(p, q)
	lambda := new(big.Int).Mul(new(big.Int).Sub(p, big.NewInt(1)), new(big.Int).Sub(q, big.NewInt(1)))

	publicKey := &PublicKey{N: n}
	privateKey := &PrivateKey{Lambda: lambda, PublicKey: *publicKey}

	return &Paillier{PublicKey: publicKey, PrivateKey: privateKey}, nil
}

// -- Encrypt encrypts a message
func (paillier *Paillier) Encrypt(message *big.Int) (*big.Int, error) {
	r, err := rand.Int(rand.Reader, paillier.PublicKey.N)
	if err != nil {
		return nil, err
	}

	gcd := new(big.Int).GCD(nil, nil, r, paillier.PublicKey.N)
	if gcd.Cmp(big.NewInt(1)) != 0 {
		r, err = rand.Int(rand.Reader, paillier.PublicKey.N)
		if err != nil {
			return nil, err
		}
	}

	nSquared := new(big.Int).Mul(paillier.PublicKey.N, paillier.PublicKey.N)
	gr := new(big.Int).Exp(r, big.NewInt(1), paillier.PublicKey.N)
	cn := new(big.Int).Exp(paillier.PublicKey.N.Add(paillier.PublicKey.N, big.NewInt(1)), message, nSquared)
	ciphertext := new(big.Int).Mul(cn, gr)
	ciphertext.Mod(ciphertext, nSquared)

	return ciphertext, nil
}

// -- Decrypt decrypts a ciphertext
func (paillier *Paillier) Decrypt(ciphertext *big.Int) *big.Int {
	nSquared := new(big.Int).Mul(paillier.PublicKey.N, paillier.PublicKey.N)
	gcdexResult := new(big.Int).GCD(nil, nil, paillier.PrivateKey.Lambda, nSquared)
	lambdaInverse := new(big.Int).Div(big.NewInt(1), gcdexResult)
	m := new(big.Int).Exp(ciphertext, paillier.PrivateKey.Lambda, nSquared)
	l := new(big.Int).Div(new(big.Int).Sub(m, big.NewInt(1)), paillier.PublicKey.N)
	plaintext := new(big.Int).Mul(l, lambdaInverse)
	plaintext.Mod(plaintext, paillier.PublicKey.N)

	return plaintext
}

// -- AddCiphertexts: adds two ciphertexts homomorphically
func (paillier *Paillier) AddCiphertexts(cipher1, cipher2 *big.Int) *big.Int {
	nSquared := new(big.Int).Mul(paillier.PublicKey.N, paillier.PublicKey.N)
	sum := new(big.Int).Mul(cipher1, cipher2)
	sum.Mod(sum, nSquared)

	return sum
}

func main() {
	// Generate Paillier key pair
	paillier, err := NewPaillier()
	if err != nil {
		panic(err)
	}

	// Messages to encrypt
	message1 := big.NewInt(20)
	message2 := big.NewInt(30)

	// Encrypt the messages
	cipher1, err := paillier.Encrypt(message1)
	if err != nil {
		panic(err)
	}
	cipher2, err := paillier.Encrypt(message2)
	if err != nil {
		panic(err)
	}

	// Homomorphically add the ciphertexts
	cipherSum := paillier.AddCiphertexts(cipher1, cipher2)

	// Decrypt the result
	sum := paillier.Decrypt(cipherSum)

	// Print results
	fmt.Println("Message 1:", message1)
	fmt.Println("Message 2:", message2)
	fmt.Println("\nCiphertext 1:", cipher1)
	fmt.Println("Ciphertext 2:", cipher2)
	fmt.Println("\nEncrypted sum:", cipherSum)
	fmt.Println("Decrypted sum:", sum)
}


*/

// ====================== Working now (todo: clean up and make modular) ========================
package main

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

// -- Paillier struct to hold public and private keys
type Paillier struct {
	PublicKey  *PublicKey
	PrivateKey *PrivateKey
}

// -- PublicKey struct
type PublicKey struct {
	N *big.Int
	G *big.Int
}

// -- PrivateKey struct
type PrivateKey struct {
	Lambda *big.Int
	Mu     *big.Int
	PublicKey
}

// -- NewPaillier generates a new Paillier key pair
func NewPaillier() (*Paillier, error) {
	// Choose two large random prime numbers p and q
	p, err := rand.Prime(rand.Reader, 1024)
	if err != nil {
		return nil, err
	}
	q, err := rand.Prime(rand.Reader, 1024)
	if err != nil {
		return nil, err
	}

	n := new(big.Int).Mul(p, q)
	nSquared := new(big.Int).Mul(n, n)

	// Calculate lambda = lcm(p-1, q-1)
	// lcm(a, b) = (a * b) / gcd(a, b)
	pMinus1 := new(big.Int).Sub(p, big.NewInt(1))
	qMinus1 := new(big.Int).Sub(q, big.NewInt(1))
	gcd := new(big.Int).GCD(nil, nil, pMinus1, qMinus1)
	lambda := new(big.Int).Mul(pMinus1, qMinus1)
	lambda.Div(lambda, gcd)

	// g = n + 1
	g := new(big.Int).Add(n, big.NewInt(1))

	// Pre-compute mu = (L(g^lambda mod n^2))^-1 mod n
	m := new(big.Int).Exp(g, lambda, nSquared)
	l := new(big.Int).Sub(m, big.NewInt(1))
	l.Div(l, n)
	mu := new(big.Int).ModInverse(l, n)
	if mu == nil {
		return nil, fmt.Errorf("modular inverse for mu could not be calculated")
	}

	publicKey := &PublicKey{N: n, G: g}
	privateKey := &PrivateKey{Lambda: lambda, Mu: mu, PublicKey: *publicKey}

	return &Paillier{PublicKey: publicKey, PrivateKey: privateKey}, nil
}

// -- Encrypt encrypts a message
func (paillier *Paillier) Encrypt(message *big.Int) (*big.Int, error) {
	// message must be in range [0, N)
	if message.Cmp(big.NewInt(0)) < 0 || message.Cmp(paillier.PublicKey.N) >= 0 {
		return nil, fmt.Errorf("message is out of range")
	}

	// Choose a random r in Z*_n
	var r *big.Int
	var err error
	for {
		r, err = rand.Int(rand.Reader, paillier.PublicKey.N)
		if err != nil {
			return nil, err
		}
		if new(big.Int).GCD(nil, nil, r, paillier.PublicKey.N).Cmp(big.NewInt(1)) == 0 {
			break
		}
	}

	nSquared := new(big.Int).Mul(paillier.PublicKey.N, paillier.PublicKey.N)

	// c = g^m * r^n mod n^2
	g_m := new(big.Int).Exp(paillier.PublicKey.G, message, nSquared)
	r_n := new(big.Int).Exp(r, paillier.PublicKey.N, nSquared)
	ciphertext := new(big.Int).Mul(g_m, r_n)
	ciphertext.Mod(ciphertext, nSquared)

	return ciphertext, nil
}

// -- Decrypt decrypts a ciphertext
func (paillier *Paillier) Decrypt(ciphertext *big.Int) *big.Int {
	nSquared := new(big.Int).Mul(paillier.PublicKey.N, paillier.PublicKey.N)

	// L(c^lambda mod n^2)
	m := new(big.Int).Exp(ciphertext, paillier.PrivateKey.Lambda, nSquared)
	l := new(big.Int).Sub(m, big.NewInt(1))
	l.Div(l, paillier.PublicKey.N)

	// (L * mu) mod n
	plaintext := new(big.Int).Mul(l, paillier.PrivateKey.Mu)
	plaintext.Mod(plaintext, paillier.PublicKey.N)

	return plaintext
}

// -- AddCiphertexts: adds two ciphertexts homomorphically
func (paillier *Paillier) AddCiphertexts(cipher1, cipher2 *big.Int) *big.Int {
	nSquared := new(big.Int).Mul(paillier.PublicKey.N, paillier.PublicKey.N)
	sum := new(big.Int).Mul(cipher1, cipher2)
	sum.Mod(sum, nSquared)

	return sum
}

func main() {
	// Generate Paillier key pair
	paillier, err := NewPaillier()
	if err != nil {
		panic(err)
	}

	// Messages to encrypt
	message1 := big.NewInt(50383)
	message2 := big.NewInt(30)
	expectedSum := new(big.Int).Add(message1, message2)

	// Encrypt the messages
	cipher1, err := paillier.Encrypt(message1)
	if err != nil {
		panic(err)
	}
	cipher2, err := paillier.Encrypt(message2)
	if err != nil {
		panic(err)
	}

	// --- Individual Decryption Check ---
	decrypted1 := paillier.Decrypt(cipher1)
	decrypted2 := paillier.Decrypt(cipher2)

	fmt.Println("--- Individual Decryption Check ---")
	fmt.Printf("Original Message 1: %s\n", message1)
	fmt.Printf("Decrypted Message 1: %s\n", decrypted1)
	fmt.Printf("Decryption Correct for Message 1: %t\n\n", message1.Cmp(decrypted1) == 0)

	fmt.Printf("Original Message 2: %s\n", message2)
	fmt.Printf("Decrypted Message 2: %s\n", decrypted2)
	fmt.Printf("Decryption Correct for Message 2: %t\n\n", message2.Cmp(decrypted2) == 0)

	// Homomorphically add the ciphertexts
	cipherSum := paillier.AddCiphertexts(cipher1, cipher2)

	// Decrypt the result
	sum := paillier.Decrypt(cipherSum)

	// --- Homomorphic Addition Check ---
	fmt.Println("--- Homomorphic Addition Check ---")
	fmt.Printf("Expected Sum: %s\n", expectedSum)
	fmt.Printf("Decrypted Sum: %s\n", sum)
	fmt.Printf("Homomorphic Addition Correct: %t\n", expectedSum.Cmp(sum) == 0)
}
