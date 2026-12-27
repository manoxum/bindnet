package com.bindnet.node.core

import com.bindnet.node.core.pairing.ProtocolJson
import java.net.URI
import java.net.URLDecoder
import java.util.Base64
import kotlinx.serialization.Serializable

const val DEFAULT_DISCOVER_PORT = 8531

/** Host que o nginx do computador reconhece no canal direto. */
const val DIRECT_DOMAIN = "mesh-direct.bindnet.internal"

/**
 * Canal até o computador: `host:porta` (rede local) ou `https://dominio`
 * (gateway). As regras seguem services/backend/internal/pairing/address.go.
 */
object Channel {
    private val hostPattern = Regex("^[a-z0-9]([a-z0-9.-]*[a-z0-9])?$")

    fun isGateway(channel: String) = channel.startsWith("https://")

    /** Normaliza o que o utilizador escreve; devolve null se não servir. */
    fun normalize(raw: String): String? {
        val value = raw.trim().trimEnd('/').lowercase()
        if (value.contains("://")) return normalizeGateway(value)
        val host = value.substringBefore(':')
        val port = if (':' in value) value.substringAfter(':').toIntOrNull() else DEFAULT_DISCOVER_PORT
        if (port == null || port !in 1..65535 || !hostPattern.matches(host)) return null
        return "$host:$port"
    }

    private fun normalizeGateway(value: String): String? {
        val uri = runCatching { URI(value) }.getOrNull() ?: return null
        val host = uri.host ?: return null
        val plain = uri.userInfo == null && uri.query == null && uri.fragment == null && uri.path.isNullOrEmpty()
        if (uri.scheme != "https" || !plain || '.' !in host || !hostPattern.matches(host)) return null
        return if (uri.port == -1 || uri.port == 443) "https://$host" else "https://$host:${uri.port}"
    }

    fun host(channel: String): String = channel.removePrefix("https://").substringBefore(':')

    /** Porta TLS dos serviços: a do gateway, ou 443 no canal direto. */
    fun servicePort(channel: String): Int =
        if (isGateway(channel)) channel.removePrefix("https://").substringAfter(':', "443").toInt() else 443

    /** Host HTTP do site do computador neste canal. */
    fun serviceHost(channel: String): String = if (isGateway(channel)) channel.removePrefix("https://") else DIRECT_DOMAIN

    /** Base da API de emparelhamento neste canal. */
    fun pairingBase(channel: String): String =
        (if (isGateway(channel)) channel else "http://${host(channel)}") + "/_bindnet/pairing"
}

/**
 * Convite do painel: `bindnet://pair?f=<fingerprint>&n=<nome>&g=<gateway>&c=<canais>`.
 * A forma antiga, `?d=<JSON em base64url>`, dava um QR denso; ainda se aceita.
 */
@Serializable
data class Invite(
    val name: String = "",
    val fingerprint: String,
    val gateway: String = "",
    val channels: List<String> = emptyList(),
) {
    fun addresses(): List<String> = (channels + gateway).mapNotNull { if (it.isBlank()) null else Channel.normalize(it) }.distinct()

    companion object {
        private const val PREFIX = "bindnet://pair?"
        private val fingerprintPattern = Regex("^[a-f0-9]{16,128}$")

        fun parse(text: String): Invite? {
            val value = text.trim()
            if (!value.startsWith(PREFIX) || value.length > 8192) return null
            val fields = value.removePrefix(PREFIX).split('&').associate { it.substringBefore('=') to it.substringAfter('=', "") }
            return runCatching { fields["d"]?.let(::fromJson) ?: fromFields(fields) }.getOrNull()
                ?.takeIf { fingerprintPattern.matches(it.fingerprint) && it.addresses().isNotEmpty() }
        }

        private fun fromJson(data: String): Invite =
            ProtocolJson.decodeFromString(String(Base64.getUrlDecoder().decode(data), Charsets.UTF_8))

        private fun fromFields(fields: Map<String, String>) = Invite(
            name = URLDecoder.decode(fields["n"].orEmpty(), "UTF-8"),
            fingerprint = fields["f"].orEmpty(),
            gateway = fields["g"].orEmpty().let { if (it.isEmpty()) "" else "https://$it" },
            channels = fields["c"].orEmpty().split(',').filter { it.isNotEmpty() },
        )
    }
}
