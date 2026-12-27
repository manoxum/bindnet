package com.bindnet.node.core.pairing

import com.bindnet.node.core.peer.PeerException
import com.bindnet.node.core.peer.PeerHttp
import com.bindnet.node.core.peer.Reply
import java.io.IOException
import javax.net.SocketFactory
import okhttp3.Dns

/** Identidade deste celular na malha. */
data class DeviceIdentity(val fingerprint: String, val name: String, val caPem: String)

/** Último contacto bem-sucedido: por onde foi e quanto demorou. */
data class Link(val channel: String, val millis: Long)

/** API de emparelhamento do computador (services/backend/internal/pairing). */
class PairingClient(dns: Dns = Dns.SYSTEM, sockets: SocketFactory = SocketFactory.getDefault()) {
    internal val http = PeerHttp(dns, sockets)

    @Volatile var link: Link? = null
        private set

    fun identity(channel: String): PeerIdentity = decode(http.call(channel, "GET", "/identity").body)

    /** Decisão do dono: o celular não recebe ligações, por isso consulta. */
    fun decision(pairing: Pairing): AcceptReply =
        firstChannel(pairing.route) { decode(http.call(it, "GET", "/${pairing.id}/accept").body) }

    /**
     * Estado assinado. Só uma resposta com assinatura válida muda canais, CA e
     * oferta; sem ela só conta o fim, e apenas do Bindnet esperado.
     */
    fun sync(pairing: Pairing): Pairing = try {
        firstChannel(pairing.route) { channel -> syncChannel(channel, pairing) }
    } catch (error: PeerException) {
        if (error.status in setOf(404, 410) && peerAnswers(pairing)) {
            pairing.copy(ended = "o computador já não reconhece este emparelhamento")
        } else throw error
    }

    /** Tempo de resposta do computador neste canal; só conta uma resposta assinada por ele. */
    fun reach(channel: String, pairing: Pairing): Long {
        val suffix = "/${pairing.id}/status"
        val (reply, elapsed) = timed { http.call(channel, "GET", suffix, pairing = pairing) }
        verify(reply, suffix, pairing)
        return elapsed
    }

    private fun <T> timed(block: () -> T): Pair<T, Long> {
        val started = System.nanoTime()
        return block() to (System.nanoTime() - started) / 1_000_000
    }

    private fun syncChannel(channel: String, pairing: Pairing): Pairing {
        val suffix = "/${pairing.id}/status"
        val (reply, elapsed) = timed { http.call(channel, "GET", suffix, pairing = pairing) }
        val status = decode<StatusMessage>(reply.body)
        if (status.fingerprint != pairing.peerFingerprint) throw IOException("respondeu outro Bindnet")
        if (status.state != PeerState.ACTIVE) return pairing.copy(ended = "o computador terminou o emparelhamento")
        verify(reply, suffix, pairing)
        link = Link(channel, elapsed)
        return pairing.synced(status)
    }

    internal fun signedCall(method: String, suffix: String, body: ByteArray?, pairing: Pairing): ByteArray =
        firstChannel(pairing.route) { channel ->
            val reply = http.call(channel, method, suffix, body, pairing)
            verify(reply, suffix, pairing)
            reply.body
        }

    private fun verify(reply: Reply, suffix: String, pairing: Pairing) {
        val refused = PairingCrypto.verify(
            pairing.sharedKey, PairingCrypto.RESPONSE_METHOD, PeerHttp.SIGNED_PREFIX + suffix,
            reply.timestamp, reply.signature, reply.body, now(),
        )
        if (refused != null) throw IOException(refused)
    }

    /** Cancela o pedido pendente ou revoga (assinado) o emparelhamento ativo. */
    fun end(pairing: Pairing) {
        val action = if (pairing.active) "/revoke" else "/cancel"
        firstChannel(pairing.route) { http.call(it, "POST", "/${pairing.id}$action", ByteArray(0), pairing) }
    }

    private fun peerAnswers(pairing: Pairing) =
        pairing.route.any { runCatching { identity(it).fingerprint == pairing.peerFingerprint }.getOrDefault(false) }

    /** Tenta os canais por ordem; uma recusa (4xx) só conta se nenhum servir. */
    internal fun <T> firstChannel(channels: List<String>, attempt: (String) -> T): T {
        var refusal: PeerException? = null
        val failures = mutableListOf<String>()
        for (channel in channels) {
            try {
                return attempt(channel)
            } catch (error: PeerException) {
                if (error.status < 500 && refusal == null) refusal = error
                failures += "$channel: ${error.message}"
            } catch (error: IOException) {
                failures += "$channel: ${error.message}"
            } catch (error: IllegalArgumentException) {
                failures += "$channel: resposta inválida"
            }
        }
        throw refusal ?: IOException("O computador não respondeu (${failures.joinToString("; ").ifEmpty { "nenhum canal conhecido" }})")
    }

    internal inline fun <reified T> decode(body: ByteArray): T = ProtocolJson.decodeFromString(String(body, Charsets.UTF_8))

    private fun now() = System.currentTimeMillis() / 1000
}
