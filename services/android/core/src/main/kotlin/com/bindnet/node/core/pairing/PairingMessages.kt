package com.bindnet.node.core.pairing

import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json

/** JSON do protocolo: campos desconhecidos (versões mais novas) são ignorados. */
val ProtocolJson = Json {
    ignoreUnknownKeys = true
    encodeDefaults = true
    explicitNulls = false
}

/** Pedido de emparelhamento (requestMessage no backend). */
@Serializable
data class PairingRequest(
    val id: String,
    val fingerprint: String,
    val nodeName: String,
    val discoverPort: String = "0",
    val publicKey: String,
    val ca: String,
    val offerEnabled: Boolean = false,
    val offerServices: List<String> = emptyList(),
    val consume: Boolean = true,
    val mobile: Boolean = true,
)

@Serializable
data class PeerIdentity(val fingerprint: String = "", val nodeName: String = "")

/** Resposta pública da descoberta, usada na busca na rede. */
@Serializable
data class DiscoverInfo(val nodeName: String = "", val fingerprint: String = "", val gateway: String = "")

@Serializable
data class AcceptMessage(
    val fingerprint: String,
    val nodeName: String = "",
    val gateway: String = "",
    val channels: List<String> = emptyList(),
    val publicKey: String,
    val ca: String,
    val offerEnabled: Boolean = false,
    val offerServices: List<String>? = null,
    val expiresAt: String? = null,
)

/** Aceitação deste celular a um pedido do computador: só consome. */
@Serializable
data class PhoneAccept(
    val fingerprint: String,
    val nodeName: String,
    val publicKey: String,
    val ca: String,
    val offerEnabled: Boolean = false,
    val offerServices: List<String> = emptyList(),
    val consume: Boolean = true,
)

@Serializable
data class AcceptReply(val state: String, val accept: AcceptMessage? = null)

@Serializable
data class StatusMessage(
    val state: String,
    val fingerprint: String = "",
    val offerEnabled: Boolean = false,
    val offerServices: List<String>? = null,
    val expiresAt: String? = null,
    val gateway: String = "",
    val channels: List<String>? = null,
    val ca: String = "",
)

/** Pedido do certificado de um nome para a chave (SPKI em base64) deste celular. */
@Serializable
data class CertificateRequest(val name: String, val publicKey: String)

@Serializable
data class CertificateReply(val certificate: String)

/** Permissão de VPN dada pelo computador (services/backend/internal/mobilevpn). */
@Serializable
data class VpnGrant(
    val state: String = NONE,
    /** O celular pode escolher o país (senão o dono fixou a saída). */
    val choose: Boolean = true,
    val country: String = "",
    val countries: List<String> = emptyList(),
) {
    companion object {
        const val NONE = "none"
        const val REQUESTED = "requested"
        const val ALLOWED = "allowed"
        const val DENIED = "denied"
    }
}

@Serializable
data class VpnRequest(val country: String)

object PeerState {
    const val PENDING = "pending_in"
    const val ACTIVE = "active"
}
