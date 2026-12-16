package main

// ConfigDemo é idêntica a exemplo/pedido.json (conferido em teste).
var ConfigDemo = Config{Seed: 752, Pessoas: 3, Empresas: 2, Pedidos: 3, Anonimizar: false}

func LoteDemo() Lote { return Gerar(ConfigDemo) }
