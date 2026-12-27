package com.bindnet.node.core.peer

import com.bindnet.node.core.Channel
import com.bindnet.node.core.DIRECT_DOMAIN
import com.bindnet.node.core.pairing.Pairing
import com.bindnet.node.core.pairing.PairingCrypto
import com.bindnet.node.core.tunnel.OutsideNetwork
import java.io.IOException
import java.net.InetSocketAddress
import java.util.concurrent.ExecutorCompletionService
import java.util.concurrent.ExecutorService
import java.util.concurrent.TimeUnit
import javax.net.ssl.SSLSocket
import javax.net.ssl.SSLSocketFactory

/** Ligação TLS já verificada ao computador e o canal por onde foi. */
class Upstream(val socket: SSLSocket, val channel: String) {
    /** Cabeçalhos que substituem os do cliente neste canal. */
    fun headers(name: String, token: String): Map<String, String> {
        // O computador escolhe o serviço pelo nome em X-Bindnet-Host, depois de
        // conferir se o emparelhamento do token o pode usar.
        return mapOf("Host" to Channel.serviceHost(channel), "X-Bindnet-Host" to name, PairingCrypto.HEADER_TOKEN to token)
    }
}

/**
 * Escolhe o canal até o computador: rede local e gateway em corrida, com avanço
 * para a rede local. Só conta um canal cujo certificado se verifique (CA do
 * emparelhamento na rede local, CAs públicas no gateway), por isso o token
 * nunca chega a outro servidor que tenha ficado com o mesmo IP.
 */
class ChannelDialer(
    private val outside: OutsideNetwork,
    private val pool: ExecutorService,
    private val publicTls: SSLSocketFactory = SSLSocketFactory.getDefault() as SSLSocketFactory,
    private val directPort: Int = 443,
) {
    @Volatile private var preferred: String? = null
    @Volatile private var trusted: Pair<String, SSLSocketFactory>? = null

    /** Canal que serviu a última ligação (mostrado no app). */
    val lastChannel: String? get() = preferred

    /** A rede mudou: volta a comparar os canais. */
    fun reset() {
        preferred = null
    }

    fun dial(pairing: Pairing): Upstream {
        val route = pairing.route
        preferred?.takeIf { it in route }?.let { channel ->
            runCatching { return connect(channel, pairing) }
            preferred = null
        }
        return race(route, pairing).also { preferred = it.channel }
    }

    /** Confirma que o canal serve os serviços (TLS verificado), sem o escolher. */
    fun probe(channel: String, pairing: Pairing) = closeQuietly(connect(channel, pairing).socket)

    private fun race(route: List<String>, pairing: Pairing): Upstream {
        val attempts = ExecutorCompletionService<Upstream>(pool)
        val (gateways, direct) = route.partition(Channel::isGateway)
        var pending = direct.onEach { attempts.submit { connect(it, pairing) } }.size
        var waiting = gateways
        val failures = mutableListOf<String>()
        while (pending > 0 || waiting.isNotEmpty()) {
            val done = when {
                pending == 0 -> null
                waiting.isEmpty() -> attempts.take()
                else -> attempts.poll(DIRECT_HEAD_START_MS, TimeUnit.MILLISECONDS)
            }
            if (done == null) {
                pending += waiting.onEach { attempts.submit { connect(it, pairing) } }.size
                waiting = emptyList()
                continue
            }
            pending--
            val result = runCatching { done.get() }
            result.onSuccess { winner ->
                val losers = pending
                if (losers > 0) pool.execute { repeat(losers) { runCatching { attempts.take().get().socket.close() } } }
                return winner
            }
            failures += result.exceptionOrNull()?.cause?.message ?: "falha"
        }
        throw IOException(failures.distinct().joinToString("; ").ifEmpty { "nenhum canal conhecido" })
    }

    private fun connect(channel: String, pairing: Pairing): Upstream {
        val gateway = Channel.isGateway(channel)
        val host = Channel.host(channel)
        val port = if (gateway) Channel.servicePort(channel) else directPort
        val address = outside.resolve(host).firstOrNull() ?: throw IOException("$host sem endereço")
        val plain = outside.tcpSocket(address)
        try {
            plain.connect(InetSocketAddress(address, port), if (gateway) 10_000 else 2_500)
            plain.tcpNoDelay = true
            plain.soTimeout = 10_000
            val factory = if (gateway) publicTls else peerTls(pairing.peerCa)
            val socket = factory.createSocket(plain, if (gateway) host else DIRECT_DOMAIN, port, true) as SSLSocket
            socket.sslParameters = socket.sslParameters.apply { endpointIdentificationAlgorithm = "HTTPS" }
            socket.startHandshake()
            socket.soTimeout = 0
            return Upstream(socket, channel)
        } catch (error: Exception) {
            closeQuietly(plain)
            throw IOException("$channel: ${error.message}", error)
        }
    }

    private fun peerTls(ca: String): SSLSocketFactory {
        trusted?.let { if (it.first == ca) return it.second }
        return PeerTrust(ca).sockets.also { trusted = ca to it }
    }

    private companion object {
        const val DIRECT_HEAD_START_MS = 400L
    }
}

fun closeQuietly(resource: AutoCloseable) {
    runCatching { resource.close() }
}
