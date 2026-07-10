# Supported languages

| API key | Required main file | Compile command | Run command |
| --- | --- | --- | --- |
| `python3` | `main.py` | — | `python3 main.py` |
| `bash` | `main.sh` | — | `bash main.sh` |
| `node` | `main.js` | — | `node main.js` |
| `c` | `main.c` | `gcc -O2 -o program main.c` | `./program` |
| `cpp` | `main.cpp` | `g++ -O2 -o program main.cpp` | `./program` |
| `java` | `Main.java` | `javac Main.java` | `java Main` |
| `verilog` | `main.v` | `iverilog -o program main.v` | `vvp program` |

Extra non-hidden files may be submitted when a program needs supporting modules or headers. The required main file must always be included. Commands are selected by the server registry and cannot be overridden by a request.
