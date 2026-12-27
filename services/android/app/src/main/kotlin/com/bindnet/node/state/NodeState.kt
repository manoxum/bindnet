package com.bindnet.node.state

import com.bindnet.node.core.pairing.Pairing
import com.bindnet.node.core.peer.ChannelHealth
import kotlinx.serialization.Serializable

@Serializable
data class NodeState(
    val caPem: String,
    val pairing: Pairing? = null,
    /** O utilizador quer a ligação ligada (só um «Desligar» a apaga). */
    val wanted: Boolean = true,
    /** Internet deste celular pela VPN do computador. */
    val serverVpn: Boolean = false,
    val favorites: Set<String> = emptySet(),
    /** Não se deixa encontrar pelos computadores da rede. */
    val hidden: Boolean = false,
)

/** Último teste aos canais; active é o que leva os serviços agora. */
data class ChannelsState(val results: List<ChannelHealth> = emptyList(), val active: String? = null, val checking: Boolean = false) {
    val working: Int get() = results.count { it.working }
}
