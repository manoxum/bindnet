package com.bindnet.node.core.pairing

import com.bindnet.node.core.DEFAULT_DISCOVER_PORT
import com.bindnet.node.core.certificates.Certificates
import com.bindnet.node.core.proxy.HttpRequestHead
import java.io.ByteArrayOutputStream
import java.io.IOException
import java.net.InetAddress
import java.net.InetSocketAddress
import java.net.ServerSocket
import java.net.Socket
import java.util.concurrent.Executors
import java.util.concurrent.Semaphore
import kotlinx.serialization.Serializable
import kotlinx.serialization.encodeToString

private val uuid = Regex("^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$")
private val hex = Regex("^[a-f0-9]{16,128}$")
private val key = Regex("^[a-f0-9]{64}$")

/** Pedido de um computador (requestMessage no backend); já traz o que ele liberta. */
@Serializable
data class ComputerRequest(
    val id: String,
    val fingerprint: String,
    val nodeName: String = "",
    val gateway: String = "",
    val channels: List<String> = emptyList(),
    val publicKey: String,
    val ca: String,
    val offerEnabled: Boolean = false,
    val offerServices: List<String>? = null,
    val expiresAt: String? = null,
) {
    fun valid(): Boolean = uuid.matches(id) && hex.matches(fingerprint) && key.matches(publicKey) &&
        nodeName.length <= 100 && runCatching { Certificates.parseCa(ca) }.isSuccess

    /** O endereço de onde o pedido veio é o caminho que se sabe que funciona. */
    fun from(source: String): ComputerRequest = copy(channels = (listOf(source) + channels).distinct())
}

/**
 * Deixa o computador encontrar este celular na rede local e pedir-lhe o
 * emparelhamento. Só existe enquanto o app está aberto e sem computador; diz
 * apenas o nome e a identificação, e nada muda sem a pessoa aceitar.
 */
class PhoneListener(
    private val identity: PeerIdentity,
    port: Int = PORT,
    /** Mostra o pedido; false quando já há outro à espera de resposta. */
    private val onRequest: (ComputerRequest) -> Boolean,
) : AutoCloseable {
    private val server = ServerSocket().apply {
        reuseAddress = true
        bind(InetSocketAddress(port))
    }
    private val pool = Executors.newCachedThreadPool()
    private val slots = Semaphore(MAX_CLIENTS)
    val port: Int get() = server.localPort

    init {
        pool.execute { accept() }
    }

    private fun accept() {
        while (!server.isClosed) {
            val socket = runCatching { server.accept() }.getOrNull() ?: continue
            if (!local(socket.inetAddress) || !slots.tryAcquire()) {
                socket.close()
                continue
            }
            pool.execute {
                try {
                    socket.use(::serve)
                } catch (_: IOException) {
                    // Ligação interrompida ou pedido inválido: não há a quem responder.
                } finally {
                    slots.release()
                }
            }
        }
    }

    private fun serve(socket: Socket) {
        socket.soTimeout = TIMEOUT_MS
        val input = socket.getInputStream().buffered()
        val head = HttpRequestHead.read(input) ?: return
        val (status, body) = when ("${head.method} ${head.target.substringBefore('?')}") {
            "GET /discover/info" -> 200 to ProtocolJson.encodeToString(DiscoverInfo(identity.nodeName, identity.fingerprint))
            "POST /_bindnet/pairing/inbox" -> {
                val size = head.header("Content-Length")?.toLongOrNull() ?: 0
                if (size !in 1..MAX_BODY) 413 to "pedido demasiado grande"
                else receive(ByteArrayOutputStream().also { head.copyBody(input, it) }.toByteArray(), socket.inetAddress)
            }
            else -> 404 to "não existe"
        }
        val data = body.toByteArray()
        val type = if (status == 200) "application/json" else "text/plain; charset=utf-8"
        val answer = "HTTP/1.1 $status Bindnet\r\nContent-Type: $type\r\nContent-Length: ${data.size}\r\nConnection: close\r\n\r\n"
        socket.getOutputStream().run {
            write(answer.toByteArray() + data)
            flush()
        }
    }

    private fun receive(body: ByteArray, source: InetAddress): Pair<Int, String> {
        val request = runCatching { ProtocolJson.decodeFromString<ComputerRequest>(String(body)) }.getOrNull()
        return when {
            request == null || !request.valid() -> 400 to "pedido inválido"
            !onRequest(request.from("${source.hostAddress}:$DEFAULT_DISCOVER_PORT")) -> 409 to "o celular já tem outro pedido por responder"
            else -> 200 to ProtocolJson.encodeToString(identity)
        }
    }

    override fun close() {
        server.close()
        pool.shutdown()
    }

    companion object {
        /** Porta onde o computador procura celulares (PhonePort no backend). */
        const val PORT = 8532
        private const val MAX_CLIENTS = 8
        private const val MAX_BODY = 256L * 1024
        private const val TIMEOUT_MS = 4_000

        /** Só a rede local: nunca se responde a quem chega pela internet. */
        fun local(address: InetAddress): Boolean = address.isSiteLocalAddress || address.isLoopbackAddress
    }
}
