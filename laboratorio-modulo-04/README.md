# Laboratório isolado — módulo 4

Este código não é parte do patchd. Ele demonstra testes unitários com entradas fictícias e biblioteca padrão Go.

```bash
go test -v ./...
go vet ./...
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
```

Para observar uma falha proposital, remova temporariamente `"macos"` do caso `case "darwin", "macos":` e repita `go test` antes de restaurar a linha. Não publique a mudança proposital no projeto principal.
