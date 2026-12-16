package main

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

// ARA 752 — Gerador de Dados de Teste.
// Tudo aqui é FICTÍCIO: nomes, empresas e pedidos são inventados por um
// PRNG determinístico com seed. CPF/CNPJ têm dígitos verificadores válidos
// (para passar em validação de formato nos seus testes), mas NÃO são
// documentos de pessoas/empresas reais e não devem ser usados como tal.

const AvisoFicticio = "dados 100% fictícios gerados localmente — CPF/CNPJ válidos só no dígito verificador, não são documentos reais"

const DataReferencia = "2026-12-15"

// --- PRNG determinístico (splitmix64): mesma seed, mesmo lote, sempre. ---

type rng struct{ estado uint64 }

func novoRNG(seed int64) *rng {
	// Mistura a seed para seeds vizinhas (752, 753) gerarem lotes bem diferentes.
	return &rng{estado: uint64(seed)*0x9E3779B97F4A7C15 + 0x123456789ABCDEF}
}

func (r *rng) proximo() uint64 {
	r.estado += 0x9E3779B97F4A7C15
	z := r.estado
	z = (z ^ (z >> 30)) * 0xBF58476D1CE4E5B9
	z = (z ^ (z >> 27)) * 0x94D049BB133111EB
	return z ^ (z >> 31)
}

// intn devolve [0, n).
func (r *rng) intn(n int) int {
	if n <= 0 {
		return 0
	}
	return int(r.proximo() % uint64(n))
}

func (r *rng) escolha(opcoes []string) string { return opcoes[r.intn(len(opcoes))] }

// --- Tipos ---

type Pessoa struct {
	Nome       string `json:"nome"`
	CPF        string `json:"cpf_ficticio"`
	Nascimento string `json:"nascimento"`
	Email      string `json:"email"`
	Telefone   string `json:"telefone"`
	Endereco   string `json:"endereco"`
	Cidade     string `json:"cidade"`
	UF         string `json:"uf"`
}

type Empresa struct {
	RazaoSocial  string `json:"razao_social"`
	NomeFantasia string `json:"nome_fantasia"`
	CNPJ         string `json:"cnpj_ficticio"`
	Segmento     string `json:"segmento"`
	Cidade       string `json:"cidade"`
	UF           string `json:"uf"`
	Email        string `json:"email"`
}

type Pedido struct {
	Codigo     string `json:"codigo"`
	Cliente    string `json:"cliente_ficticio"`
	Produto    string `json:"produto"`
	Quantidade int    `json:"quantidade"`
	Valor      string `json:"valor"`
	ValorCent  int    `json:"valor_centavos"`
	Status     string `json:"status"`
	Data       string `json:"data"`
}

type Config struct {
	Seed       int64 `json:"seed"`
	Pessoas    int   `json:"pessoas"`
	Empresas   int   `json:"empresas"`
	Pedidos    int   `json:"pedidos"`
	Anonimizar bool  `json:"anonimizar"`
}

type Lote struct {
	Seed        int64     `json:"seed"`
	Referencia  string    `json:"data_referencia"`
	Aviso       string    `json:"aviso"`
	Anonimizado bool      `json:"anonimizado"`
	Pessoas     []Pessoa  `json:"pessoas"`
	Empresas    []Empresa `json:"empresas"`
	Pedidos     []Pedido  `json:"pedidos"`
}

func (c Config) normalizar() Config {
	if c.Pessoas == 0 && c.Empresas == 0 && c.Pedidos == 0 {
		c.Pessoas, c.Empresas, c.Pedidos = 3, 2, 3
	}
	limitar := func(v int) int {
		if v < 0 {
			return 0
		}
		if v > 500 {
			return 500
		}
		return v
	}
	c.Pessoas, c.Empresas, c.Pedidos = limitar(c.Pessoas), limitar(c.Empresas), limitar(c.Pedidos)
	return c
}

// --- Catálogos fictícios ---

var primeirosNomes = []string{
	"Alice", "Bruno", "Clara", "Diego", "Elisa", "Felipe", "Gisele", "Heitor",
	"Iara", "João", "Karina", "Lucas", "Marina", "Nicolas", "Otávio", "Paula",
	"Rafael", "Sofia", "Tomás", "Valentina", "Wagner", "Yasmin", "André", "Beatriz",
	"Caio", "Daniela", "Eduardo", "Fernanda", "Gustavo", "Helena",
}

var sobrenomes = []string{
	"Almeida", "Barbosa", "Cardoso", "Dias", "Esteves", "Ferreira", "Gomes", "Henriques",
	"Ignácio", "Junqueira", "Klein", "Lima", "Monteiro", "Nogueira", "Oliveira", "Peixoto",
	"Queiroz", "Ribeiro", "Sales", "Teixeira", "Uchoa", "Vasconcelos", "Xavier", "Zanetti",
}

var cidades = []struct{ nome, uf, ddd string }{
	{"São Paulo", "SP", "11"}, {"Campinas", "SP", "19"}, {"Belo Horizonte", "MG", "31"},
	{"Curitiba", "PR", "41"}, {"Porto Alegre", "RS", "51"}, {"Salvador", "BA", "71"},
	{"Recife", "PE", "81"}, {"Fortaleza", "CE", "85"}, {"Goiânia", "GO", "62"},
	{"Florianópolis", "SC", "48"}, {"Vitória", "ES", "27"}, {"Manaus", "AM", "92"},
	{"Belém", "PA", "91"}, {"Natal", "RN", "84"}, {"João Pessoa", "PB", "83"},
}

var ruas = []string{
	"Rua das Acácias", "Avenida Central", "Rua do Comércio", "Travessa das Flores",
	"Rua Projetada B", "Avenida das Nações", "Rua São Jorge", "Alameda dos Ipês",
	"Rua Voluntários da Pátria", "Estrada Velha",
}

var bairros = []string{
	"Centro", "Jardim Aurora", "Vila Esperança", "Alto da Serra",
	"Bairro Industrial", "Parque das Águas", "Nova Cidade", "Santa Clara",
}

var segmentos = []string{
	"comércio varejista", "logística", "software", "alimentação",
	"construção civil", "saúde suplementar", "educação", "agronegócio",
}

var radicaisEmpresa = []string{
	"Vetor", "Alvorada", "Ponte Alta", "Três Irmãos", "Horizonte", "Boa Praça",
	"Campo Verde", "Atlântica", "Serra Azul", "Porto das Palmas", "Nova Era", "Ipê Roxo",
}

var produtos = []struct {
	nome     string
	centavos int
}{
	{"Camiseta de algodão (teste)", 5990}, {"Caderno pautado 200 folhas", 3490},
	{"Garrafa térmica 750 ml", 8990}, {"Mochila urbana 20 L", 18990},
	{"Teclado mecânico ABNT2", 24990}, {"Cadeira de escritório", 74900},
	{"Kit de ferramentas 32 peças", 15990}, {"Livro de receitas regionais", 7990},
	{"Fone de ouvido com fio", 11990}, {"Luminária de mesa LED", 13990},
}

var statusPedido = []string{"aguardando pagamento", "separando no estoque", "enviado", "entregue", "cancelado"}

// --- CPF / CNPJ fictícios com dígito verificador válido ---

func digitoCPF(d []int, pesoInicial int) int {
	soma := 0
	for i, v := range d {
		soma += v * (pesoInicial - i)
	}
	dv := (soma * 10) % 11
	if dv == 10 {
		dv = 0
	}
	return dv
}

func gerarCPF(r *rng) string {
	d := make([]int, 9)
	for i := range d {
		d[i] = r.intn(10)
	}
	// Evita sequências repetidas (111.111.111-11 etc.), inválidas por regra.
	iguais := true
	for _, v := range d[1:] {
		if v != d[0] {
			iguais = false
		}
	}
	if iguais {
		d[8] = (d[8] + 1) % 10
	}
	d = append(d, digitoCPF(d, 10))
	d = append(d, digitoCPF(d, 11))
	return fmt.Sprintf("%d%d%d.%d%d%d.%d%d%d-%d%d",
		d[0], d[1], d[2], d[3], d[4], d[5], d[6], d[7], d[8], d[9], d[10])
}

func digitoCNPJ(d []int) int {
	pesos := []int{6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
	// Usa os últimos len(d) pesos (12 dígitos -> começa no 5; 13 -> no 6).
	inicio := len(pesos) - len(d)
	soma := 0
	for i, v := range d {
		soma += v * pesos[inicio+i]
	}
	resto := soma % 11
	if resto < 2 {
		return 0
	}
	return 11 - resto
}

func gerarCNPJ(r *rng) string {
	d := make([]int, 0, 14)
	for i := 0; i < 8; i++ {
		d = append(d, r.intn(10))
	}
	d = append(d, 0, 0, 0, 1) // filial 0001 (matriz fictícia)
	d = append(d, digitoCNPJ(d))
	d = append(d, digitoCNPJ(d))
	return fmt.Sprintf("%d%d.%d%d%d.%d%d%d/%d%d%d%d-%d%d",
		d[0], d[1], d[2], d[3], d[4], d[5], d[6], d[7], d[8], d[9], d[10], d[11], d[12], d[13])
}

func soDigitos(s string) []int {
	var d []int
	for _, c := range s {
		if c >= '0' && c <= '9' {
			d = append(d, int(c-'0'))
		}
	}
	return d
}

// ValidarCPF confere os dígitos verificadores (formato, não existência real).
func ValidarCPF(s string) bool {
	d := soDigitos(s)
	if len(d) != 11 {
		return false
	}
	iguais := true
	for _, v := range d[1:] {
		if v != d[0] {
			iguais = false
		}
	}
	if iguais {
		return false
	}
	return digitoCPF(d[:9], 10) == d[9] && digitoCPF(d[:10], 11) == d[10]
}

// ValidarCNPJ confere os dígitos verificadores (formato, não existência real).
func ValidarCNPJ(s string) bool {
	d := soDigitos(s)
	if len(d) != 14 {
		return false
	}
	iguais := true
	for _, v := range d[1:] {
		if v != d[0] {
			iguais = false
		}
	}
	if iguais {
		return false
	}
	return digitoCNPJ(d[:12]) == d[12] && digitoCNPJ(d[:13]) == d[13]
}

// --- Geração do lote ---

func semAcento(s string) string {
	var b strings.Builder
	for _, c := range strings.ToLower(s) {
		switch c {
		case 'á', 'à', 'ã', 'â':
			b.WriteRune('a')
		case 'é', 'ê':
			b.WriteRune('e')
		case 'í':
			b.WriteRune('i')
		case 'ó', 'õ', 'ô':
			b.WriteRune('o')
		case 'ú':
			b.WriteRune('u')
		case 'ç':
			b.WriteRune('c')
		default:
			if unicode.IsLetter(c) || unicode.IsDigit(c) {
				b.WriteRune(c)
			}
		}
	}
	return b.String()
}

func gerarPessoa(r *rng) Pessoa {
	primeiro := r.escolha(primeirosNomes)
	sobrenome := r.escolha(sobrenomes)
	cidade := cidades[r.intn(len(cidades))]
	ano := 1962 + r.intn(44) // 1962–2005
	mes := 1 + r.intn(12)
	dia := 1 + r.intn(28)
	return Pessoa{
		Nome:       primeiro + " " + sobrenome,
		CPF:        gerarCPF(r),
		Nascimento: fmt.Sprintf("%02d/%02d/%d", dia, mes, ano),
		Email: fmt.Sprintf("%s.%s%d@exemplo.com.br",
			semAcento(primeiro), semAcento(sobrenome), r.intn(90)+10),
		Telefone: fmt.Sprintf("(%s) 9%04d-%04d", cidade.ddd, r.intn(10000), r.intn(10000)),
		Endereco: fmt.Sprintf("%s, %d — %s", r.escolha(ruas), 12+r.intn(2900), r.escolha(bairros)),
		Cidade:   cidade.nome,
		UF:       cidade.uf,
	}
}

func gerarEmpresa(r *rng) Empresa {
	radical := r.escolha(radicaisEmpresa)
	segmento := r.escolha(segmentos)
	cidade := cidades[r.intn(len(cidades))]
	sufixo := r.escolha([]string{"LTDA", "ME", "S.A.", "EI"})
	return Empresa{
		RazaoSocial:  fmt.Sprintf("%s %s %s", radical, tituloSegmento(segmento), sufixo),
		NomeFantasia: radical,
		CNPJ:         gerarCNPJ(r),
		Segmento:     segmento,
		Cidade:       cidade.nome,
		UF:           cidade.uf,
		Email:        fmt.Sprintf("contato@%s.exemplo.com.br", semAcento(strings.ReplaceAll(radical, " ", ""))),
	}
}

func tituloSegmento(s string) string {
	partes := strings.Fields(s)
	for i, p := range partes {
		r := []rune(p)
		r[0] = unicode.ToUpper(r[0])
		partes[i] = string(r)
	}
	return strings.Join(partes, " ")
}

func gerarPedido(r *rng, indice int, clientes []string) Pedido {
	prod := produtos[r.intn(len(produtos))]
	qtd := 1 + r.intn(5)
	centavos := prod.centavos * qtd
	cliente := "Cliente de Teste"
	if len(clientes) > 0 {
		cliente = clientes[r.intn(len(clientes))]
	}
	// Datas fixas em torno da referência (nov–dez/2026), sem relógio do sistema.
	mes := 11 + r.intn(2)
	dia := 1 + r.intn(28)
	return Pedido{
		Codigo:     fmt.Sprintf("PED-%04d", indice+1),
		Cliente:    cliente,
		Produto:    prod.nome,
		Quantidade: qtd,
		Valor:      FormatarBRL(centavos),
		ValorCent:  centavos,
		Status:     r.escolha(statusPedido),
		Data:       fmt.Sprintf("%02d/%02d/2026", dia, mes),
	}
}

// FormatarBRL formata centavos como R$ 1.234,56.
func FormatarBRL(centavos int) string {
	reais, cent := centavos/100, centavos%100
	s := fmt.Sprintf("%d", reais)
	var partes []string
	for len(s) > 3 {
		partes = append([]string{s[len(s)-3:]}, partes...)
		s = s[:len(s)-3]
	}
	partes = append([]string{s}, partes...)
	return fmt.Sprintf("R$ %s,%02d", strings.Join(partes, "."), cent)
}

// Gerar produz o lote completo. Mesma config => mesmo lote, byte a byte.
func Gerar(cfg Config) Lote {
	cfg = cfg.normalizar()
	r := novoRNG(cfg.Seed)
	lote := Lote{
		Seed: cfg.Seed, Referencia: DataReferencia, Aviso: AvisoFicticio,
		Anonimizado: cfg.Anonimizar,
		Pessoas:     make([]Pessoa, 0, cfg.Pessoas),
		Empresas:    make([]Empresa, 0, cfg.Empresas),
		Pedidos:     make([]Pedido, 0, cfg.Pedidos),
	}
	clientes := make([]string, 0, cfg.Pessoas)
	for i := 0; i < cfg.Pessoas; i++ {
		p := gerarPessoa(r)
		clientes = append(clientes, p.Nome)
		lote.Pessoas = append(lote.Pessoas, p)
	}
	for i := 0; i < cfg.Empresas; i++ {
		lote.Empresas = append(lote.Empresas, gerarEmpresa(r))
	}
	for i := 0; i < cfg.Pedidos; i++ {
		lote.Pedidos = append(lote.Pedidos, gerarPedido(r, i, clientes))
	}
	if cfg.Anonimizar {
		lote = AnonimizarLote(lote)
	}
	return lote
}

// --- Anonimização / mascaramento ---

func MascararNome(nome string) string {
	partes := strings.Fields(nome)
	if len(partes) == 0 {
		return "***"
	}
	iniciais := make([]string, len(partes))
	for i, p := range partes {
		iniciais[i] = string([]rune(p)[0]) + "."
	}
	return strings.Join(iniciais, " ")
}

func MascararCPF(cpf string) string {
	d := soDigitos(cpf)
	if len(d) != 11 {
		return "***.***.***-**"
	}
	return fmt.Sprintf("***.***.***-%d%d", d[9], d[10])
}

func MascararCNPJ(cnpj string) string {
	d := soDigitos(cnpj)
	if len(d) != 14 {
		return "**.***.***/****-**"
	}
	return fmt.Sprintf("**.***.***/****-%d%d", d[12], d[13])
}

func MascararEmail(email string) string {
	arroba := strings.Index(email, "@")
	if arroba <= 0 {
		return "***@exemplo.com.br"
	}
	return string([]rune(email)[0]) + "***" + email[arroba:]
}

func MascararTelefone(tel string) string {
	d := soDigitos(tel)
	if len(d) < 4 {
		return "(**) *****-****"
	}
	ult := d[len(d)-4:]
	return fmt.Sprintf("(**) *****-%d%d%d%d", ult[0], ult[1], ult[2], ult[3])
}

func AnonimizarPessoa(p Pessoa) Pessoa {
	p.Nome = MascararNome(p.Nome)
	p.CPF = MascararCPF(p.CPF)
	p.Nascimento = "**/**/" + p.Nascimento[len(p.Nascimento)-4:]
	p.Email = MascararEmail(p.Email)
	p.Telefone = MascararTelefone(p.Telefone)
	p.Endereco = "Rua ***, nº *** — Bairro ***"
	// Cidade/UF ficam: úteis para estatística, não identificam sozinhas.
	return p
}

func AnonimizarEmpresa(e Empresa) Empresa {
	e.RazaoSocial = MascararNome(e.RazaoSocial)
	e.NomeFantasia = MascararNome(e.NomeFantasia)
	e.CNPJ = MascararCNPJ(e.CNPJ)
	e.Email = MascararEmail(e.Email)
	return e
}

// AnonimizarLote mascara todos os campos sensíveis do lote.
func AnonimizarLote(l Lote) Lote {
	l.Anonimizado = true
	for i := range l.Pessoas {
		l.Pessoas[i] = AnonimizarPessoa(l.Pessoas[i])
	}
	for i := range l.Empresas {
		l.Empresas[i] = AnonimizarEmpresa(l.Empresas[i])
	}
	for i := range l.Pedidos {
		l.Pedidos[i].Cliente = MascararNome(l.Pedidos[i].Cliente)
	}
	return l
}

var (
	reCPF   = regexp.MustCompile(`\d{3}\.\d{3}\.\d{3}-\d{2}`)
	reCNPJ  = regexp.MustCompile(`\d{2}\.\d{3}\.\d{3}/\d{4}-\d{2}`)
	reEmail = regexp.MustCompile(`[\w.+-]+@[\w-]+\.[\w.-]+`)
)

// AnonimizarTexto mascara CPF, CNPJ e e-mails encontrados num texto livre
// (ex.: log colado). Útil antes de compartilhar um trecho para depuração.
func AnonimizarTexto(s string) string {
	s = reCNPJ.ReplaceAllStringFunc(s, MascararCNPJ)
	s = reCPF.ReplaceAllStringFunc(s, MascararCPF)
	s = reEmail.ReplaceAllStringFunc(s, MascararEmail)
	return s
}

// ResumoTexto é a saída legível da CLI/demo.
func (l Lote) ResumoTexto() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Lote fictício ARA 752 — seed %d · referência %s%s\n", l.Seed, l.Referencia,
		map[bool]string{true: " · ANONIMIZADO", false: ""}[l.Anonimizado])
	fmt.Fprintf(&b, "Aviso: %s.\n\n", l.Aviso)
	fmt.Fprintf(&b, "PESSOAS (%d)\n", len(l.Pessoas))
	for _, p := range l.Pessoas {
		fmt.Fprintf(&b, "  %s · CPF fictício %s · nasc. %s\n    %s · %s\n    %s — %s/%s\n",
			p.Nome, p.CPF, p.Nascimento, p.Email, p.Telefone, p.Endereco, p.Cidade, p.UF)
	}
	fmt.Fprintf(&b, "\nEMPRESAS (%d)\n", len(l.Empresas))
	for _, e := range l.Empresas {
		fmt.Fprintf(&b, "  %s (%s) · CNPJ fictício %s\n    %s — %s/%s · %s\n",
			e.RazaoSocial, e.NomeFantasia, e.CNPJ, e.Segmento, e.Cidade, e.UF, e.Email)
	}
	fmt.Fprintf(&b, "\nPEDIDOS (%d)\n", len(l.Pedidos))
	total := 0
	for _, p := range l.Pedidos {
		total += p.ValorCent
		fmt.Fprintf(&b, "  %s · %s · %dx %s = %s · %s · %s\n",
			p.Codigo, p.Cliente, p.Quantidade, p.Produto, p.Valor, p.Status, p.Data)
	}
	fmt.Fprintf(&b, "Total dos pedidos: %s\n", FormatarBRL(total))
	return b.String()
}
