# Partial Homomorphic Encryption (PHE)
### Description
The Paillier cryptosystem is a partially homomorphic encryption (PHE) scheme that supports additive operations on encrypted data. This means you can add two encrypted numbers together or multiply an encrypted number by a non-encrypted constant, and the decryption of the result will be the correct sum or product.

### Homomorphic properties 
The Paillier cryptosystem is not fully homomorphic, as it cannot perform arbitrary computations on encrypted data. The homomorphic properties it does possess are: 
- Encrypted addition of plaintexts: Multiplying two ciphertexts decrypts to the sum of their corresponding plaintexts: $Dec(E(m_{1})\cdot E(m_{2}))=m_{1}+m_{2}$
- Encrypted multiplication by a plaintext constant: Raising a ciphertext to the power of a plaintext constant decrypts to the product of the plaintext and the constant: $Dec(E(m_{1})^{m_{2}})=m_{1}\cdot m_{2}$ 

### How Paillier enables these operations 
The homomorphic nature of the Paillier scheme stems from its mathematical construction. Specifically, it relies on the **Decisional Composite Residuosity Assumption (DCRA)**, which is the computational difficulty of deciding whether a number is a composite residue.  
The key to its homomorphic properties is how multiplication in the ciphertext space corresponds to addition in the plaintext space.  
When you multiply two ciphertexts, the exponents are added together during decryption.  

### Applications
The additive homomorphic property of the Paillier cryptosystem makes it suitable for specific use cases where data privacy must be maintained during simple computations.  
- Electronic voting: The votes can be individually encrypted before being submitted. An election official can multiply all the encrypted votes, and the result will decrypt to the total number of votes. The official sees only the final tally, not how any individual voted.
- Secure auctions: The system can prevent fraudulent bids by enabling the auctioneer to process bid calculations without seeing the actual bid amounts. The result, like the winning bid, can be revealed while the privacy of individual bidders is preserved.
- Privacy-preserving data aggregation: A cloud service can be used to aggregate data from multiple private sources without ever accessing the unencrypted information.  

### Limitations and disadvantages
Despite its utility, the Paillier cryptosystem has significant limitations:
- Partial, not full homomorphic encryption: Paillier only supports addition and scalar multiplication.  
To perform more complex operations, such as multiplying two encrypted numbers, other cryptographic schemes or techniques are required.
- Performance overhead: Calculations on ciphertexts are generally slower and require more computing resources than calculations on plaintext.
- Malleability: The homomorphic property that allows computations also makes the ciphertext malleable. An attacker could potentially alter a ciphertext in a predictable way that changes the result upon decryption. Though this may be a desirable feature for some applications, it makes the scheme vulnerable to adaptive chosen-ciphertext attacks (IND-CCA2).

### The algorithm
- Key generation: The use of (p-1)*(q-1) as lambda is correct only if p and q are both large primes. A more robust implementation calculates lambda from the **least common multiple (lcm)** which is lcm(p-1, q-1). It also defines a generator g = 1+n and pre-computes the modular multiplicative inverse mu for decryption.
- Encryption: The formula is $c=g^{m}\cdot r^{n}\quad (\bmod n^{2})$.
- Decryption: The formula is $m=L(c^{\lambda }\quad (\bmod n^{2}))\cdot \mu \quad (\bmod n)$,  
where the function $L(x)=(x-1)/n$.
- The ModInverse function, which is a method of big.Int, calculates the modular multiplicative inverse. For two integers a and n, ModInverse finds a number x such that: $a\cdot x\equiv 1\quad (\bmod n)$  
This is crucial for the Paillier decryption process. In the NewPaillier function, we calculate mu, which is the modular inverse of $l = L(g^\lambda \pmod{n^2})$  with respect to n:  
```shell
        mu := new(big.Int).ModInverse(l, n)  
```
Here, l is the value from the intermediate decryption step, and n is part of the public key. This mu value is stored in the private key and used to "undo" the final part of the encryption in the Decrypt function. The modular inverse is essential because division modulo \(n\) isn't a standard operation, so it's replaced by multiplication by the modular inverse.

##### Purpose of the L function
In Paillier decryption, the L function is a critical component of the decryption algorithm.  
It is defined as: $L(x)=\frac{x-1}{n}$ In the Decrypt method, this is implemented as:
```shell
        l := new(big.Int).Sub(m, big.NewInt(1))
        l.Div(l, paillier.PublicKey.N)
```

Additionally, this function is to extract the plaintext message from an intermediate value $m = c^\lambda \pmod{n^2}$ . The **mathematical proof of the Paillier system** shows that m is congruent to $1 + m \cdot n \pmod{n^2}$ . The L function essentially "strips away" the 1 and divides by n to isolate the original message m. Without this function, you would be left with a value that doesn't correspond to the original plaintext.


##### Security implications of leaking the random 'r'
Leaking the random number r used in Paillier encryption would be a catastrophic security failure, allowing anyone to decrypt the message without the private key. The encryption formula is $c=g^{m}\cdot r^{n}\quad (\bmod n^{2})$ .If an attacker knows c, g, m, and the public key components (n), and also the secret random number r, they can easily solve for the plaintext m. Here's how the attack would work:
1- Isolate the $g^{m}$ term:
    The attacker can compute $r^{n}\quad (\bmod n^{2})$ .Then they can find the modular inverse of $r^{n}$, let's call it $(r^{n})^{-1}$ .The attacker computes: $g^{m}\equiv c\cdot (r^{n})^{-1}\quad (\bmod n^{2})$

2- Solve for the plaintext m:
    With $g^{m}$ isolated, the attacker now has a discrete logarithm problem to solve: find m from $g^{m}$.However, with the Paillier system, the structure allows a much simpler solution. The attacker can use the same L function as the legitimate decryptor to extract the plaintext m from $g^{m}\quad (\bmod n^{2})$.This is because the plaintext can be recovered with a simplified version of the decryption logic, effectively bypassing the need for the private key entirely.  
In short, leaking r completely breaks the security of the Paillier cryptosystem for any ciphertext generated with that specific random value. ***This highlights why the randomness (r) must be kept secret and should never be reused for multiple encryptions***.

# ########################################################################
# --- What we should do then to completely remove the Security issues? ---
# Full Homomorphic Encryption (FHE)

Full Homomorphic Encryption (FHE) is a cryptosystem that allows for arbitrary computation on encrypted data without ever needing to decrypt it. This ability to perform both unlimited additions and unlimited multiplications on encrypted data is what distinguishes it from partially homomorphic schemes like Paillier. 
In practical terms, FHE is often described as the **"Holy Grail"** of cryptography because it enables data processing in untrusted environments, such as a third-party cloud, without ever revealing the sensitive plaintext.

### How FHE differs from PHE
While Paillier uses a simpler mathematical structure that can only handle one type of operation (addition) unlimitedly, FHE relies on more complex mathematical foundations, often involving ***lattice-based cryptography***.  
A key innovation that made FHE possible was the **"bootstrapping"** technique introduced by **Craig Gentry** in 2009.  
Homomorphic operations naturally introduce a certain amount of "noise" into the ciphertext, which, if left unchecked, would eventually corrupt the data and make decryption impossible.  
Bootstrapping is a procedure that "refreshes" the ciphertext by reducing its noise level, allowing for an unlimited number of operations.  

### Advantages of FHE
- Enables secure cloud computing: Organizations can outsource data processing to cloud providers, allowing the provider to perform computations and deliver an encrypted result without ever seeing the raw data.
- Privacy-preserving data collaboration: Multiple parties can jointly analyze combined datasets without sharing their private data with one another. Each party submits encrypted data, the cloud performs the computation, and the result is known only to the parties with the decryption key.
- Enhanced data security: FHE offers end-to-end encryption, protecting data not only at rest (storage) and in transit (transfer) but also while it is being actively processed (in use).
- Better regulatory compliance: Companies in heavily regulated industries like healthcare and finance can use FHE to perform analytics on sensitive data while remaining compliant with privacy laws, such as ***HIPAA*** or ***GDPR***.
- Confidential AI and machine learning: FHE allows machine learning models to be trained and run on encrypted datasets, so both the training data and the model predictions remain confidential. This is especially valuable in fields like medical research, where patient data privacy is critical.

# Summary
```shell
A Full Homomorphic Encryption (FHE) is a highly complex cryptographic scheme that cannot be implemented from scratch in a simple Go program like the Paillier example.  
Real-world FHE requires sophisticated mathematical primitives, complex parameter setups, and advanced techniques like bootstrapping to handle an unlimited number of operations.I would not recommend anyone to do it unless you are an expert in Cryptography. For this reason, a fully implemented version is given by a well known group of developers/contributors from the tuneinsight gihub repo with a robust implementations of state-of-the-art schemes like BFV, BGV, and CKKS:
```
Click <a href="https://github.com/tuneinsight/lattigo" target="_blank">here</a> to visit the website.

https://github.com/tuneinsight/lattigo

# ###############################################################################