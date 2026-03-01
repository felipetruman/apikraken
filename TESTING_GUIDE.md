# 🧪 Guia de Teste - Primeira Vez

> **Teste como um usuário que acabou de clonar o repositório**

---

## 📋 Pré-requisitos

Antes de começar, verifique se tem:

- ✅ **Go 1.22+** instalado
- ✅ **Git** instalado
- ✅ **Docker** (opcional, para infraestrutura)
- ✅ Acesso à internet

---

## 🚀 Passo a Passo Completo

### **PASSO 1: Clonar o Repositório**

```bash
# Clone o projeto
git clone https://github.com/felipetruman/apikraken.git

# Entre no diretório
cd apikraken

# Verifique a estrutura
ls -la
```

**Esperado:** Ver arquivos como README.md, Makefile, go.mod, diretórios cmd/, pkg/, etc.

---

### **PASSO 2: Verificar Dependências**

```bash
# Verificar versão do Go
go version
# Esperado: go version go1.22.x ou superior

# Verificar se Docker está disponível (opcional)
docker --version
docker compose version
```

---

### **PASSO 3: Instalar Dependências Go**

```bash
# Baixar dependências
go mod download

# Ou usar o Makefile
make deps
```

**Esperado:** Download completo sem erros

---

### **PASSO 4: Build do Projeto**

```bash
# Build simples
make build

# Ou build otimizado (recomendado)
make godtier
```

**Esperado:**

- Criação do binário `kraken` na raiz
- Mensagem: "Binary: kraken (X.X MB)"

---

### **PASSO 5: Verificar Instalação**

```bash
# Testar versão
./kraken --version

# Ver help
./kraken --help
```

**Esperado:**

```
kraken version 2.0.0

COMMANDS:
   recon-all   Pipeline completo (10 etapas)
   hunt-llama  Caca Ollama/Llama/AI self-hosted
   validate    Valida endpoints e filtra gold/lixo
   nuclei      Nuclei nos gold endpoints
```

---

### **PASSO 6: Criar Arquivo de Teste**

```bash
# Criar arquivo com URLs de teste
cat > test-urls.txt << 'EOF'
https://httpbin.org/get
https://httpbin.org/json
https://jsonplaceholder.typicode.com/posts/1
EOF

# Verificar conteúdo
cat test-urls.txt
```

---

### **PASSO 7: Testar Comando Validate**

```bash
# Executar validação
./kraken validate test-urls.txt
```

**Esperado:**

```
INFO[...] gold endpoint  score=7 url="https://httpbin.org/get"
INFO[...] gold endpoint  score=7 url="https://httpbin.org/json"
INFO[...] gold endpoint  score=7 url="https://jsonplaceholder.typicode.com/posts/1"
INFO[...] validated 3 URLs, 3 gold
```

✅ **Se aparecer "3 gold", está funcionando!**

---

### **PASSO 8: Testar Comando Hunt-Llama**

```bash
# Criar arquivo de alvos
echo "httpbin.org" > ai-test.txt

# Executar hunt-llama
./kraken hunt-llama ai-test.txt
```

**Esperado:**

- Scan nas portas de AI
- Provavelmente não encontrará nada em httpbin.org (é esperado)
- Sem erros

---

### **PASSO 9: Testar Recon-All (Opcional - mais demorado)**

```bash
# Executar recon completo em um domínio pequeno
./kraken --verbose recon-all httpbin.org
```

**Esperado:**

- [1/10] Subdomain enumeration...
- [2/10] Live host probing...
- ... até [10/10]

⏱️ **Tempo:** ~2-3 minutos

---

### **PASSO 10: Instalar Globalmente (Opcional)**

```bash
# Instalar para usar em qualquer lugar
make install

# Testar global
kraken --version
```

**Esperado:** Funcionar de qualquer diretório

---

### **PASSO 11: Testar com Docker (Opcional)**

```bash
# Subir infraestrutura
docker-compose up -d

# Verificar status
docker-compose ps

# Testar endpoints
# - Elasticsearch: http://localhost:19200
# - Redis: localhost:16379
```

---

### **PASSO 12: Verificar Testes**

```bash
# Rodar testes unitários
make test
```

**Esperado:**

```
ok  	pkg/cache
ok  	pkg/index
ok  	pkg/scanner
ok  	pkg/secrets
ok  	pkg/utils
ok  	pkg/validator
```

---

## ✅ Checklist de Validação

- [ ] Clone funcionou
- [ ] `go version` >= 1.22
- [ ] `make build` criou binário
- [ ] `./kraken --version` mostra 2.0.0
- [ ] `./kraken validate test-urls.txt` encontrou gold endpoints
- [ ] `./kraken hunt-llama` rodou sem erros
- [ ] `make test` passou (opcional)
- [ ] Docker subiu (opcional)

---

## 🎯 Teste Rápido (30 segundos)

```bash
# Tudo em um comando:
git clone https://github.com/felipetruman/apikraken.git && cd apikraken && make godtier && ./kraken validate test-urls.txt
```

---

## 🐛 Troubleshooting

### Erro: "go: command not found"

**Solução:** Instalar Go 1.22+ https://golang.org/dl/

### Erro: "cannot find module"

**Solução:**

```bash
go mod tidy
go mod download
```

### Erro: "permission denied"

**Solução:**

```bash
chmod +x kraken
# ou
make install
```

### Erro: "connection refused"

**Solução:** Verificar conexão com internet

---

## 📞 Suporte

Se encontrar problemas:

1. Verificar README.md
2. Abrir issue no GitHub
3. Verificar docs/SAFE_URLS.md

---

**Pronto para usar o ApiKraken!** 🐙🚀
