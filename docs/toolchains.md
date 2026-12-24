# Toolchains

Each language is defined by one directory in `toolchains/`. No other file refers to a specific language.

```
toolchains/lua/
  install.sh      installs the toolchain at image build time
  language.yaml   compile and run commands, default limits
  testdata/       sample programs for the integration tests
```
