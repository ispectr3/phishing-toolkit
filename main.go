// ============================================================================
// Phishing Toolkit - Servidor de Campanhas de Phishing para Red Team
// Uso exclusivo em engagements autorizados e ambientes controlados.
// ============================================================================

package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/ispectr3/phishing-toolkit/server"
)

const (
	Red    = "\033[0;31m"
	Green  = "\033[0;32m"
	Yellow = "\033[1;33m"
	Blue   = "\033[0;34m"
	Cyan   = "\033[0;36m"
	Bold   = "\033[1m"
	Reset  = "\033[0m"
)

func banner() {
	fmt.Println(Cyan)
	fmt.Println(`  ____  _     _     _     _             `)
	fmt.Println(` |  _ \| |__ (_)___| |__ (_)_ __   __ _ `)
	fmt.Println(` | |_) | '_ \| / __| '_ \| | '_ \ / _' |`)
	fmt.Println(` |  __/| | | | \__ \ | | | | | | | (_| |`)
	fmt.Println(` |_|   |_| |_|_|___/_| |_|_|_| |_|\__, |`)
	fmt.Println(`                                   |___/ `)
	fmt.Println(` ___________    ____  __ __ __  _____ ______`)
	fmt.Println(` |           |  /    \|  |  |  |/  ___/      |`)
	fmt.Println(` |---|   |---| |  o  ||  |  |  (   \_|_|  |_|`)
	fmt.Println(`     |   |   | |     ||  ~  |  |\__  | |  |`)
	fmt.Println(`     |   |   | |  _  ||___, |  |/  \ | |  |`)
	fmt.Println(`     |   |   | |  |  ||     |  |\    | |  |`)
	fmt.Println(`     |___|   | |__|__||____/|__|  \___| |__|`)
	fmt.Println(Reset)
	fmt.Printf("  %s%sv1.0 - Red Team Phishing Server%s\n", Bold, Red, Reset)
	fmt.Printf("  %sUse apenas em engagements autorizados.%s\n\n", Yellow, Reset)
}

func main() {
	port := flag.Int("port", 8080, "Porta do servidor HTTP")
	tlsPort := flag.Int("tls-port", 8443, "Porta do servidor HTTPS")
	template := flag.String("template", "generic", "Template da pagina (generic, microsoft, google)")
	logFile := flag.String("log", "logs/captured.log", "Arquivo de log para credenciais capturadas")
	certFile := flag.String("cert", "", "Certificado TLS (PEM)")
	keyFile := flag.String("key", "", "Chave privada TLS (PEM)")
	redirect := flag.String("redirect", "https://google.com", "URL de redirecionamento apos captura")
	listTemplates := flag.Bool("list", false, "Listar templates disponiveis")
	flag.Parse()

	banner()

	if *listTemplates {
		fmt.Printf("%sTemplates disponiveis:%s\n", Bold, Reset)
		fmt.Printf("  %sgeneric%s     - Pagina de login generica\n", Green, Reset)
		fmt.Printf("  %smicrosoft%s   - Estilo Microsoft 365\n", Green, Reset)
		fmt.Printf("  %sgoogle%s      - Estilo Google Sign-In\n", Green, Reset)
		os.Exit(0)
	}

	// Cria diretorio de logs se nao existir
	if err := os.MkdirAll("logs", 0755); err != nil {
		fmt.Printf("%s[ERRO] Falha ao criar diretorio de logs: %v%s\n", Red, err, Reset)
		os.Exit(1)
	}

	cfg := server.Config{
		Port:     *port,
		TLSPort:  *tlsPort,
		Template: *template,
		LogFile:  *logFile,
		CertFile: *certFile,
		KeyFile:  *keyFile,
		Redirect: *redirect,
	}

	fmt.Printf("%s[*] Template: %s%s\n", Blue, cfg.Template, Reset)
	fmt.Printf("%s[*] Log: %s%s\n", Blue, cfg.LogFile, Reset)
	fmt.Printf("%s[*] Redirect: %s%s\n", Blue, cfg.Redirect, Reset)

	if cfg.CertFile != "" && cfg.KeyFile != "" {
		fmt.Printf("%s[*] HTTPS habilitado na porta %d%s\n", Green, cfg.TLSPort, Reset)
	}

	fmt.Printf("%s[*] Servidor rodando em http://0.0.0.0:%d%s\n\n", Green, cfg.Port, Reset)

	if err := server.Start(cfg); err != nil {
		fmt.Printf("%s[ERRO] %v%s\n", Red, err, Reset)
		os.Exit(1)
	}
}
