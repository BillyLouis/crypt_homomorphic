# crypt_homomorphic
The Paillier cryptosystem is a partially homomorphic encryption (PHE) scheme that supports additive operations on encrypted data. this implemtation does not use any third parties packages/libraries.  
Instead, it relies on the basic packages that come with the Go Languange itself.


## Todo's
```shell
1- Use message as string inputs, convert strings to HEX values, convert HEX to big.Int for the operations, then convert back to string after Decode.
2- Re-write code as a package to be able to parse private key, public key & message using diverse options  
such as over serial line, command prompt, file read & TCP/IP network transfers (preferably GRPC).
```


## Authors
- [Billy Louis](): Cryptography with Paillier, Homomorphic Encryption.


## Badges
Hardware Team: [NSAL.com](https://NSAL.com/)

[![NSA License](https://img.shields.io/badge/License-NSAL-green.svg)](https://choosealicense.com/licenses/nsal/)
