# CLAUDE.md — keyforge-hid

## Objetivo

Capa de hardware: enumera dispositivos HID conectados, los identifica por VID/PID y emite eventos de input (press/release/encoder) hacia los consumers (typically `keyforge-core`).

## Scope

- Detección y enumeración de dispositivos HID.
- Lectura de input reports de un dispositivo target.
- Emisión de `InputEvent` (estructura del schema en `keyforge-protocol`).
- Filtrado / "secuestro" del dispositivo para que el SO no reciba esos eventos en paralelo.
- Driver de la interface vendor del keypad (`internal/vendor/`): leer/escribir qué código emite cada input físico, efecto de luz y color por tecla.

**Fuera de scope:**

- No conoce bindings, perfiles ni acciones (eso es `keyforge-core`).
- No habla WebSocket (eso es responsabilidad del daemon en `keyforge-core`).
- Qué acción dispara cada código que emite un input (eso es `keyforge-core`).
- Colores por perfil, repintado al cambiar de perfil y `set_input_color`: son de core. Acá vive `Source.PaintInputs` (input id → color, hardware-agnóstico hacia afuera) y el driver de bajo nivel del keypad.

## Stack

- Go 1.24
- `github.com/karalabe/hid` (HID cross-platform) — a evaluar `github.com/sstallion/go-hid` como alternativa cuando arranquemos.
- testify (tests)
- mockery v2 (mocks)
- golangci-lint, siempre la **última release** (decisión del owner): CI usa `version: latest` y `make lint` compara la instalada con la última de GitHub (sin red avisa y corre igual). Un salto de versión mayor (v3) puede romper CI hasta migrar `.golangci.yml` y, probablemente, subir también `golangci-lint-action`.

## Layout

```
doc.go / source.go     → API pública (package hid): Discover/Provision/PaintInputs/Stream, envuelve el pipeline interno
cmd/probe/             → binario chiquito para probar detección, eventos y la interface vendor en consola
internal/
  device/              → enumeración, identificación (VID/PID), apertura, catálogo y layout del keypad
  events/              → mapping de raw input reports a InputEvent
  vendor/              → driver de la interface vendor (FF00) del keypad: leer/escribir slots de input, efecto y color RGB
```

## Dónde está el detalle (regla dura)

Este archivo tiene solo lo transversal. **Las decisiones y el porqué de cada subsistema viven en el comentario de paquete (`doc.go`) del paquete que lo implementa**, en inglés (regla de idioma del código). Antes de tocar un paquete, leé su `doc.go`. Una decisión nueva sobre un paquete se documenta en su `doc.go` en el mismo PR; acá solo se agrega si cambia una regla que cruza paquetes.

| Tema                                                                                                                                                                                                                                                      | Dónde                    |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------ |
| Contrato de la API pública: `Discover`/`DiscoverDevice`, `Provision` (ctx, idempotencia), `PaintInputs` (validación, orden, repintado de perfil), serialización vendor, sentinelas, `Stream`, `ErrAccessDenied`, `WithOnStreamOpen`, seize, seams de test | `doc.go` (raíz, `hid`)   |
| Catálogo de inputs (`Controls`, `layout`, sin `label`, `Codes`), layout mudo y layout de Windows, gamma del keypad de referencia, matcheo de access denied por SO, lector overlapped de Windows, por qué todo pasa por `device.OpenPath`                  | `internal/device/doc.go` |
| Traducción de usages a ids (`codes`), usages fuera de la tabla                                                                                                                                                                                            | `internal/events/doc.go` |
| Protocolo vendor: comandos permitidos, persistencia y reversión, límites de índices y capa, acks, reintentos, corrección de color                                                                                                                         | `internal/vendor/doc.go` |
| Flags y modos de `probe`                                                                                                                                                                                                                                  | `cmd/probe/doc.go`       |

## API pública

El package raíz `hid` (`github.com/JoniDG/keyforge-hid`) es la única superficie importable por otros módulos (p.ej. `keyforge-core`). Resumen (contrato completo en `doc.go`):

- `hid.New(opts ...Option) *Source` — wirea el pipeline real.
- `Source.Discover() (Device, error)` / `Source.DiscoverDevice() (protocol.Device, error)` — primer device reconocido (id o `protocol.Device` completo con catálogo de inputs), sin abrir ni streamear.
- `Source.Provision(ctx) error` — escribe el layout mudo de KeyForge en el keypad (persistente, idempotente).
- `Source.PaintInputs(ctx, map[string]protocol.Color) error` — pinta inputs RGB por id.
- `Source.Stream(ctx, sink) error` — bloquea entregando `protocol.InputEvent` hasta cancelar o fallar.
- Opciones: `WithSeize(bool)` (default `false`), `WithOnStreamOpen(func([]hid.Interface))`. `hid.SeizeSupport()`.
- Sentinelas: `ErrNoRecognizedDevice`, `ErrNoVendorInterface`, `ErrInputNotRGB`, `ErrInvalidColor`, `ErrVendor{Open,Write,Read,NoAck}`, `ErrAccessDenied`, `ErrSeizeNotImplemented`.
- Core usa **un único `Source`** (la serialización vendor es por `Source`).

**⚠ Layout mudo en Windows:** encoders validados en hardware; las teclas NO. Retomar desde la checklist de `docs/hid-device-keyforge-keypad.md` §5.3.

## Comandos

```bash
make build    # compila cmd/probe
make test     # unit tests con coverage
make cover    # reporte HTML de coverage
make lint     # golangci-lint (falla si la instalada no es la última release, la que usa CI)
make lint-install  # instala la última release de golangci-lint en $(go env GOPATH)/bin
make probe    # corre cmd/probe (detecta y prints eventos)
```

CI corre en Linux: build, tests y lint no ven los archivos `//go:build windows` (solo `govulncheck` los carga, con mingw). Después de tocarlos, verificarlos desde macOS con `mingw-w64` (`brew install mingw-w64`):

```bash
export CC=x86_64-w64-mingw32-gcc CGO_ENABLED=1 GOOS=windows GOARCH=amd64  # en una subshell o terminal aparte
go build ./... && go vet ./... && "$(go env GOPATH)/bin/golangci-lint" run ./...
```

Checks de seguridad en CI (`.github/workflows/ci.yml`, también semanal y manual): `govulncheck` para linux y windows en el job Test, gitleaks en el job `secrets` (historial completo en las corridas semanal/manual), CodeQL para Go (solo los archivos de linux). GitHub desactiva el `schedule` tras 60 días sin actividad en el repo; se reactiva desde la pestaña Actions. La versión de Go de la CI sale de `go.mod`. Dependabot semanal para `gomod` y `github-actions` (`.github/dependabot.yml`). Las actions de terceros van pineadas por SHA. Para auditar local: `govulncheck ./...` (y con las variables de mingw de arriba para windows).

`probe` también habla con la interface vendor (provisionar, leer/escribir slots, efecto, color, `-paint`); los flags están en `cmd/probe/doc.go`. Los cambios vendor persisten en el keypad.

## Reglas duras

### Identidad del owner

- 👤 **Identidad del owner:**
  - LICENSE / copyright / contacto público: **Jonathan Daniel Gomez** / `jonathan.d.gomez98@gmail.com`
  - Commits / GitHub: **JoniDG** / `jonathan.d.gomez98+github@gmail.com`
- 🚨 **Antes de cada commit y push:** verificar `git config user.name` = `JoniDG` y `git config user.email` = `jonathan.d.gomez98+github@gmail.com`.

### Tipado

- ❌ **Prohibido** `interface{}` y `any`. El linter `forbidigo` lo rechaza.
- Si necesitás polimorfismo → interface concreta con métodos tipados.

### Tests

- Coverage **mínimo 95%** en `internal/`. Target: ~100%.
- `cmd/` queda excluido (entrypoints triviales).
- Framework: `testify`. Naming: `Test<Type>_<Method>_When<Condition>_Should<Result>`.
- Mocks: `mockery` en subpaquetes `mocks/`.

### Capas

- `device/` no conoce `events/` ni viceversa salvo vía interfaces explícitas.
- `cmd/probe/main.go` solo hace wiring — sin lógica.

### Errores

- Wrapping obligatorio: `fmt.Errorf("device.Open: %w", err)`.
- Errores centinela en `internal/device/errors.go` cuando aparezcan.

### Cross-platform

- Cualquier código OS-specific va en archivos con build tags (`//go:build linux`, etc).
- Tests deben pasar en al menos uno de los 3 SOs sin requerir hardware específico (usar mocks).

### HID y driver vendor

- Ninguna apertura de hidapi fuera de `internal/device` llama a `hid.OpenPath` directo: todo pasa por `device.OpenPath` (porqué en `internal/device/doc.go`).
- El driver vendor solo arma los 4 comandos verificados (leer/escribir slot, efecto, color). **No** implementar el factory reset (`06 0F FF`) ni la entrada al bootloader (`5A A0`), ni exportar un "send raw". Un test lo verifica (detalle en `internal/vendor/doc.go`).

## Para Claude — cómo ayudarme acá

- Antes de proponer una librería HID, **chequeá Context7** para ver las APIs actuales (Go HID landscape cambió varias veces).
- Cuando agregues código que toque el SO directamente, **separalo con build tags** y dejá una stub testeable para los otros SOs.
- Después de cada cambio: `make test` debe pasar y coverage no bajar de 95%.
- No agregues deps a `go.mod` sin preguntar.

## Referencias

- Contexto cross-repo: [`../CLAUDE.md`](../CLAUDE.md)
- Schemas de eventos: `../keyforge-protocol/schemas/common.schema.json` ($defs/InputEvent)
- karalabe/hid: https://github.com/karalabe/hid
- sstallion/go-hid: https://github.com/sstallion/go-hid
