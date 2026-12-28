# Instruções para agentes de IA

- Leia `docs/PRD.md` antes de implementar. Não adicione nada fora do escopo.
- Uma história por branch, com commits pequenos no padrão Conventional Commits, em português.
- Prefira código simples: quem mantém o projeto precisa conseguir explicar cada linha.
- Camadas da API: `handler` (HTTP) → `service` (regras) → `repository` (DynamoDB).
- Teste comportamento, não cobertura. Rode `go vet ./...` e `go test ./...` em `api/` antes do commit.
- Scripts `.sh` precisam de fim de linha LF.
