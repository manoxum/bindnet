// Configurações do painel guardadas no Postgres (tabela panel_config) -
// antes viviam no .env do host.
export interface PanelSettings {
  /** CN que será usado se/quando uma CA nova for gerada. */
  caCommonName: string;
  /** CN da CA que existe hoje (somente leitura). */
  caCurrentCommonName: string;
  caGenerated: boolean;
  /** Fuso horário de operação (IANA), pedido no setup inicial. */
  timezone: string;
  /** Áreas de trabalho ativas; vazio = todas. */
  areas: string[];
}

// Campos omitidos não são alterados - por isso o PATCH é parcial.
export interface PanelSettingsUpdate {
  caCommonName?: string;
  timezone?: string;
  areas?: string[];
}
