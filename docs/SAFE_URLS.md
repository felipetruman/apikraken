# 🛡️ URLs Seguras para Testar - ApiKraken

> **Lista de APIs e domínios seguros, éticos e legais para testar o ApiKraken**
>
> > _Última atualização: 2026-03-01_

---

## ✅ CRITÉRIOS DE SEGURANÇA

Todas as URLs abaixo seguem:

- ✅ **APIs públicas** de propósito de teste
- ✅ **Documentação explícita** permitindo uso
- ✅ **Nenhum dado sensível** real
- ✅ **Rate limiting adequado** (não sobrecarrega)
- ✅ **Legal e ético** para portfólio/hackathons

---

## 🎯 1. APIs de Teste Oficiais (Recomendadas)

### httpbin.org ⭐ (Top Recommendation)

```
https://httpbin.org/get
https://httpbin.org/post
https://httpbin.org/json
https://httpbin.org/xml
https://httpbin.org/ip
https://httpbin.org/uuid
https://httpbin.org/headers
https://httpbin.org/user-agent
https://httpbin.org/bearer
https://httpbin.org/response-headers?freeform=test
```

**Uso:** Projetado especificamente para testar HTTP clients
**Documentação:** https://httpbin.org/

---

### Postman Echo

```
https://postman-echo.com/get
https://postman-echo.com/post
https://postman-echo.com/put
https://postman-echo.com/delete
https://postman-echo.com/time/now
https://postman-echo.com/time/format?pattern=YYYY
```

**Uso:** API de teste oficial do Postman
**Documentação:** https://docs.postman-echo.com/

---

### JSONPlaceholder (Fake REST API)

```
https://jsonplaceholder.typicode.com/posts
https://jsonplaceholder.typicode.com/posts/1
https://jsonplaceholder.typicode.com/comments
https://jsonplaceholder.typicode.com/albums
https://jsonplaceholder.typicode.com/photos
https://jsonplaceholder.typicode.com/todos
https://jsonplaceholder.typicode.com/users
```

**Uso:** Fake Online REST API para testes
**Documentação:** https://jsonplaceholder.typicode.com/
**Nota:** Dados são 100% fictícios (todos "fake")

---

## 🎮 2. Plataformas de Prática (Intencionalmente Vulneráveis)

### OWASP Vulnerable Apps ⭐

Estas são **propositalmente vulneráveis** para aprendizado:

```
# OWASP Juice Shop (instalar localmente)
# https://owasp.org/www-project-juice-shop/
# Docker: docker run --rm -p 3000:3000 bkimminich/juice-shop

# OWASP WebGoat (instalar localmente)
# https://owasp.org/www-project-webgoat/
# Docker: docker run -p 8080:8080 -t webgoat/webgoat

# DVWA - Damn Vulnerable Web Application
# https://github.com/digininja/DVWA
# Docker: docker run --rm -it -p 80:80 vulnerables/web-dvwa
```

**Nota:** Sempre execute LOCALMENTE, nunca contra versões online sem permissão!

---

### Hack The Box (HTB) - Machines

```
# Apenas máquinas "FREE" e explícitas:
# https://www.hackthebox.com/
#
# Requer cadastro gratuito
# Cada máquina tem permissão implícita para testar
# Status: RETIRED (máquinas aposentadas são 100% permitidas)
```

---

### TryHackMe - Rooms

```
# https://tryhackme.com/
#
# Salas gratuitas de prática:
# - "OpenVPN" (configuração)
# - "Welcome" (introdução)
# - "Nmap" (scanning básico)
# - "OWASP Top 10" (vulnerabilidades)
#
# Requer cadastro gratuito
```

---

## 🐛 3. Bug Bounty - Programas Autorizados

### HackerOne - Programas Públicos

```
# Lista de programas que permitem teste explícito:
# https://hackerone.com/bug-bounty-programs
#
# Exemplos de programas "safe" para iniciantes:
# - https://hackerone.com/security
# - https://hackerone.com/verizonmedia
#
# ⚠️ IMPORTANTE: Sempre leia o scope antes!
# ⚠️ Só teste o que está explicitamente no scope
```

---

### Bugcrowd - Programas Públicos

```
# https://bugcrowd.com/programs
#
# Filtrar por: "Joinable" = aberto para testes
# Exemplo: Bugcrowd's own Vulnerability Disclosure Program
```

---

### Intigriti - Programas Europeus

```
# https://www.intigriti.com/programs
#
# Bons para iniciantes:
# - Programas com "CVDP" (Vulnerability Disclosure)
# - Não requerem convite
```

---

## 🌐 4. APIs Públicas Governamentais/Abertas

### Brasil - APIs Oficiais

```
# IBGE - Dados estatísticos públicos
https://servicodados.ibge.gov.br/api/docs

# BrasilAPI - Dados públicos consolidados
https://brasilapi.com.br/docs

# Dados Abertos - Gov.br
https://dados.gov.br/

# ViaCEP - Consulta de CEPs
https://viacep.com.br/ws/01001000/json/
```

---

### APIs Internacionais Abertas

```
# NASA APIs (requer API key gratuita)
https://api.nasa.gov/
https://api.nasa.gov/planetary/apod?api_key=DEMO_KEY

# SpaceX API (público)
https://api.spacexdata.com/v4/launches/latest
https://api.spacexdata.com/v4/rockets

# Dog CEO (fotos de cachorros)
https://dog.ceo/api/breeds/image/random
https://dog.ceo/api/breeds/list/all

# Cat Facts
https://catfact.ninja/fact
https://catfact.ninja/facts?limit=5

# PokéAPI (Pokemon)
https://pokeapi.co/api/v2/pokemon/ditto
https://pokeapi.co/api/v2/pokemon?limit=10

# SWAPI (Star Wars)
https://swapi.dev/api/people/1/
https://swapi.dev/api/starships/9/
```

---

## 📊 5. APIs de Demonstração/Tutorial

### ReqRes (Teste de APIs REST)

```
https://reqres.in/api/users
https://reqres.in/api/users?page=2
https://reqres.in/api/users/2
https://reqres.in/api/unknown
```

---

### FakeStoreAPI

```
https://fakestoreapi.com/products
https://fakestoreapi.com/products/1
https://fakestoreapi.com/users
```

---

## 🚫 O QUE NÃO TESTAR (Nunca!)

### ❌ Proibido - Não teste sem autorização explícita:

```
# Bancos e instituições financeiras
# - https://www.bradesco.com.br
# - https://www.itau.com.br
# - https://www.santander.com.br

# Redes sociais (só programas oficiais de bug bounty)
# - https://facebook.com (exceto programa oficial)
# - https://instagram.com
# - https://twitter.com

# Gov sem API aberta
# - Sites de governo (.gov.br) sem APIs documentadas
# - Sistemas internos de qualquer órgão

# Qualquer site que:
# - Não seja seu
# - Não tenha API pública documentada
# - Não esteja em programa de bug bounty
# - Tenha dados reais de usuários
```

---

## 📝 EXEMPLOS DE COMANDOS SEGUROS

```bash
# ✅ Seguro - APIs de teste
kraken validate apis-teste.txt

# ✅ Seguro - Bug bounty autorizado (após ler scope!)
kraken recon-all exemplo.com  # onde exemplo.com está no HackerOne

# ✅ Seguro - Local apenas
kraken hunt-llama localhost  # sua própria máquina

# ❌ Nunca faça!
# kraken recon-all banco.com.br  # SEM AUTORIZAÇÃO
# kraken hunt-llama 192.168.1.1  # rede de outra pessoa
```

---

## 🎓 RECOMENDAÇÃO PARA PORTFÓLIO/HACKATHON

### Fluxo Ético Recomendado:

1. **Local primeiro:** Use Docker (Juice Shop, WebGoat)
2. **APIs de teste:** httpbin, jsonplaceholder
3. **Bug bounty público:** HackerOne/Bugcrowd (ler scope!)
4. **Plataformas de prática:** TryHackMe, HTB
5. **Documentar sempre:** Mostre que você segue regras!

### Exemplo de Portfólio Ético:

```
"Este projeto foi testado em:
- ✅ APIs de teste públicas (httpbin.org, jsonplaceholder)
- ✅ Aplicações vulneráveis locais (OWASP Juice Shop)
- ✅ Programas de bug bounty autorizados (HackerOne)
- ✅ Máquinas CTF de treinamento (TryHackMe)

Nenhum sistema de produção não-autorizado foi testado."
```

---

## 📞 DÚVIDAS SOBRE LEGALIDADE?

Se tiver dúvida se pode testar algo:

1. **Não teste** - Segurança primeiro
2. Procure **API oficial** de teste
3. Verifique se tem **programa de bug bounty**
4. Pergunte no Discord/comunidade
5. Consulte termos de uso do site

**Regra de ouro:** _Se não tem autorização explícita, não teste!_

---

**Lembrete:** Ética em segurança não é opcional - é obrigatória! 🛡️

---

_ApiKraken God Tier - Segurança com responsabilidade_ 🐙
