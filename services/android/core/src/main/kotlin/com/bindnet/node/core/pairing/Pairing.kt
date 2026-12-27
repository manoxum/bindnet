package com.bindnet.node.core.pairing

import com.bindnet.node.core.Channel
import com.bindnet.node.core.certificates.Certificates
import java.time.OffsetDateTime
import kotlinx.serialization.Serializable

/** Emparelhamento com o único computador que este celular usa. */
@Serializable
data class Pairing(
    val id: String,
    val privateKey: String,
    val publicKey: String,
    val peerFingerprint: String,
    val peerName: String,
    val channels: List<String>,
    val gateway: String = "",
    val peerPublicKey: String = "",
    val sharedKey: String = "",
    val peerCa: String = "",
    val services: List<String> = emptyList(),
    val expiresAt: String? = null,
    /** Motivo do fim dito pelo computador; vazio enquanto vale. */
    val ended: String = "",
    /** Foi este celular que fez o pedido; null num emparelhamento guardado antes de isto se registar. */
    val issuer: Boolean? = null,
    /** Senha de acesso deste computador, se a pessoa pediu para a guardar (o estado é cifrado). */
    val accessPassword: String = "",
) {
    val active: Boolean get() = sharedKey.isNotEmpty()

    /** Canais por ordem: rede local primeiro, gateway no fim. */
    val route: List<String> get() = (channels + gateway).filter { it.isNotBlank() }.distinct()

    val token: String get() = PairingCrypto.token(id, sharedKey)

    val verificationCode: String
        get() = if (peerPublicKey.isEmpty()) "" else PairingCrypto.verificationCode(publicKey, peerPublicKey)

    fun usable(now: OffsetDateTime = OffsetDateTime.now()): Boolean {
        val expiry = expiresAt?.let { runCatching { OffsetDateTime.parse(it) }.getOrNull() }
        return active && ended.isEmpty() && (expiry == null || now.isBefore(expiry))
    }

    /** Um nome oferecido cobre também os seus subdomínios (coveredBy no backend). */
    fun offers(name: String): Boolean = services.any { name == it || name.endsWith(".$it") }

    fun accepted(message: AcceptMessage): Pairing {
        require(message.fingerprint == peerFingerprint) { "a aceitação veio de outro Bindnet" }
        Certificates.parseCa(message.ca)
        return copy(
            peerPublicKey = message.publicKey,
            sharedKey = PairingCrypto.deriveSharedKey(privateKey, message.publicKey),
            peerCa = message.ca,
            peerName = message.nodeName.ifBlank { peerName },
            channels = cleanChannels(message.channels).ifEmpty { channels },
            gateway = Channel.normalize(message.gateway).orEmpty().ifEmpty { gateway },
            services = cleanServices(message.offerEnabled, message.offerServices),
            expiresAt = message.expiresAt,
        )
    }

    /** Aplica um status já verificado pela assinatura. */
    fun synced(status: StatusMessage): Pairing = copy(
        channels = cleanChannels(status.channels.orEmpty()).ifEmpty { channels },
        gateway = Channel.normalize(status.gateway).orEmpty(),
        peerCa = status.ca.takeIf { runCatching { Certificates.parseCa(it) }.isSuccess } ?: peerCa,
        services = cleanServices(status.offerEnabled, status.offerServices),
        expiresAt = status.expiresAt,
        ended = "",
    )

    private fun cleanChannels(values: List<String>) = values.mapNotNull(Channel::normalize).filterNot(Channel::isGateway).take(16)

    private fun cleanServices(enabled: Boolean, values: List<String>?) =
        if (!enabled) emptyList() else values.orEmpty().map { it.lowercase().trim('.') }.filter { '.' in it }.distinct()
}
