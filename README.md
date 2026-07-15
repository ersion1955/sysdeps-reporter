# sysdeps-reporter

Walks a tree of binaries and prints the shared libraries each one links against. Useful when `ldd` is absent from a scratch container or the binaries were built for another distro.

## Behaviour

- reads dynamic sections through debug/elf, debug/macho and debug/pe
- prints one `binary -> library` row per dependency, sorted by path then name
- `--missing-only` keeps only rows whose library was not found in the search path
- exits 1 when at least one dependency is unresolved, 2 on bad usage
- files that are not recognised binaries are skipped, not reported as errors

## Usage

```
sysdeps bin/ --missing-only
```

Output:

```
bin/api -> libssl.so.3
bin/api -> libz.so.1 (missing)
```

Add search roots:

```
sysdeps bin/ --lib-dir /opt/lib --lib-dir ./vendor/lib
```

JSON lines for further processing:

```
sysdeps bin/ --json
```

## Search path

Defaults: /lib, /lib64, /usr/lib, /usr/lib64, /usr/local/lib. Every `--lib-dir` is appended after those, in the order given.

## Caveats

- rpath, runpath and ld.so.cache are ignored; add directories by hand
- only direct entries are listed, no transitive closure
- PE imports are matched by DLL name, so a sibling DLL is enough to mark them present

## Tests

```
go test ./...
```
