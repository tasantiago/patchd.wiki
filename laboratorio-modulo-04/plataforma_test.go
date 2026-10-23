package laboratorio

import "testing"

func TestNormalizarPlataforma(t *testing.T) {
	casos := []struct {
		nome      string
		entrada   string
		esperado  string
		deveErrar bool
	}{
		{nome: "windows", entrada: "Windows", esperado: "windows"},
		{nome: "linux em maiusculas", entrada: "LINUX", esperado: "linux"},
		{nome: "macos com espacos", entrada: " macOS ", esperado: "darwin"},
		{nome: "darwin", entrada: "darwin", esperado: "darwin"},
		{nome: "vazio", entrada: "", deveErrar: true},
		{nome: "desconhecido", entrada: "freebsd", deveErrar: true},
	}

	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			obtido, err := normalizarPlataforma(caso.entrada)

			if (err != nil) != caso.deveErrar {
				t.Fatalf("entrada %q: erro = %v; deveErrar = %v", caso.entrada, err, caso.deveErrar)
			}
			if obtido != caso.esperado {
				t.Errorf("entrada %q: obtido %q; esperado %q", caso.entrada, obtido, caso.esperado)
			}
		})
	}
}
