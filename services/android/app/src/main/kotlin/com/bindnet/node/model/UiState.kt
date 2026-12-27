package com.bindnet.node.model

import com.bindnet.node.core.peer.FoundPeer

/** Computador proposto (QR, busca ou endereço), à espera de confirmação. */
data class Proposal(val name: String, val fingerprint: String, val addresses: List<String>)

data class UiState(
    val busy: Boolean = false,
    val message: String? = null,
    val proposal: Proposal? = null,
    val searching: Boolean = false,
    /** null = ainda não procurou na rede. */
    val found: List<FoundPeer>? = null,
    val caInstalled: Boolean = true,
    /** O Android só deixa instalar a AC pelas definições (11 ou mais recente). */
    val caManual: Boolean = false,
    val privateDns: Boolean = false,
    val vpnError: String = "",
    val portalError: String = "",
    /** Pedir à atividade que ligue já (a permissão de VPN precisa dela). */
    val connectNow: Boolean = false,
    /** Abrir o ecrã dos ficheiros (aviso ou «Partilhar» do Android). */
    val showFiles: Boolean = false,
)
