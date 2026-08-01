# Phishing Toolkit

![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Security](https://img.shields.io/badge/Red_Team-Tool-red?style=for-the-badge)
![License](https://img.shields.io/badge/License-MIT-blue?style=for-the-badge)

Servidor de phishing em Go para campanhas de red team. Serve paginas de login, captura credenciais submetidas e registra tudo em log com IP, user agent e timestamp.

> **AVISO:** Ferramenta destinada exclusivamente a testes de seguranca autorizados. O uso sem permissao explicita e ilegal.

---

## Features

- Servidor HTTP/HTTPS com suporte a TLS
- Templates prontos (generico, Microsoft 365, Google)
- Captura de credenciais via POST com logging completo
- Redirecionamento configuravel apos captura
- Log com IP real (suporta X-Forwarded-For e X-Real-IP)
- Escrita thread-safe nos logs

## Instalacao

```bash
git clone https://github.com/ispectr3/phishing-toolkit.git
cd phishing-toolkit
go build -o phish .
```

## Uso

```bash
# Servidor basico na porta 8080 com template generico
./phish

# Template Microsoft na porta 80
./phish -port 80 -template microsoft

# Com HTTPS e redirecionamento customizado
./phish -cert server.pem -key server.key -redirect "https://office.com"

# Listar templates disponiveis
./phish -list
```

### Flags

| Flag | Descricao | Padrao |
|------|-----------|--------|
| `-port` | Porta HTTP | `8080` |
| `-tls-port` | Porta HTTPS | `8443` |
| `-template` | Template da pagina | `generic` |
| `-log` | Arquivo de log | `logs/captured.log` |
| `-cert` | Certificado TLS | - |
| `-key` | Chave privada TLS | - |
| `-redirect` | URL pos-captura | `https://google.com` |
| `-list` | Listar templates | - |

## Templates

- `generic` - Login generico limpo
- `microsoft` - Estilo Microsoft 365 sign-in
- `google` - Estilo Google Accounts

Para criar um template customizado basta adicionar um arquivo HTML em `templates/` com um formulario que faca POST para `/`.

## Estrutura

```
phishing-toolkit/
├── main.go              # Entry point e CLI
├── server/
│   └── server.go        # Servidor HTTP, captura e logging
├── templates/
│   ├── generic.html     # Template generico
│   ├── microsoft.html   # Template Microsoft 365
│   └── google.html      # Template Google
├── logs/                # Credenciais capturadas
├── go.mod
├── README.md
├── LICENSE
└── .gitignore
```

## Formato do Log

```
[2026-07-31 14:30:22] IP=192.168.1.50:54321 | UserAgent=Mozilla/5.0... | email=user@corp.com | password=Welcome123
```

## Disclaimer

Esta ferramenta foi criada para fins educacionais e para uso em testes de penetracao autorizados. Qualquer uso sem autorizacao explicita do proprietario do sistema alvo e ilegal. O autor nao se responsabiliza por uso indevido.

## Licenca

[MIT](LICENSE)
