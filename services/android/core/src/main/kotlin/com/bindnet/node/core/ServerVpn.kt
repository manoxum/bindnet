package com.bindnet.node.core

import java.io.BufferedInputStream
import java.io.BufferedOutputStream
import java.io.DataInputStream
import java.io.IOException
import java.io.InputStream
import java.util.concurrent.ArrayBlockingQueue
import java.util.concurrent.Semaphore
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicLong
import kotlin.concurrent.thread
import kotlinx.serialization.Serializable

/** Bytes trocados com o computador desde que o túnel abriu. */
class Traffic {
    val sent = AtomicLong()
    val received = AtomicLong()
}

/** Estado do canal; ready = já há saída para a internet pelo servidor. */
data class VpnStatus(
    val ready: Boolean = false,
    val country: String = "",
    val exitIp: String = "",
    val error: String = "",
    val channel: String = "",
    val roundTripMs: Long? = null,
)

/**
 * Canal de pacotes até ao computador: o tráfego de internet do celular segue
 * por TLS verificado até ele e sai pela VPN que ele criou. Sem canal os pacotes
 * perdem-se de propósito: nunca saem pela rede normal.
 */
class ServerVpn(
    private val dialer: ChannelDialer,
    private val pairing: () -> Pairing?,
    private val traffic: Traffic,
    private val deliver: (ByteArray, Int) -> Unit,
    private val onStatus: (VpnStatus) -> Unit,
) : AutoCloseable {
    @Serializable
    private data class Report(val ready: Boolean = false, val exitIp: String = "", val country: String = "", val error: String = "")

    private val outgoing = ArrayBlockingQueue<ByteArray>(QUEUE)
    private val wake = Semaphore(0)
    @Volatile private var current: Upstream? = null
    @Volatile private var closed = false
    @Volatile private var status = VpnStatus()

    /** Um pacote de uma app para a internet; a fila cheia perde-o, como numa rede. */
    fun send(packet: ByteArray, length: Int) {
        if (current != null) outgoing.offer(VpnFrame.encode(VpnFrame.PACKET, packet, length))
    }

    /** Corre até close, voltando a ligar sempre que o canal cai. */
    fun run() {
        var delay = FIRST_RETRY_MS
        while (!closed) {
            val started = System.nanoTime()
            val failure = runCatching { session() }.exceptionOrNull()
            closeCurrent()
            if (closed) return
            publish(VpnStatus(error = failure?.message ?: "a ligação ao computador caiu"))
            if (System.nanoTime() - started > STABLE_NS) delay = FIRST_RETRY_MS
            if (wake.tryAcquire(delay, TimeUnit.MILLISECONDS)) delay = FIRST_RETRY_MS
            else delay = (delay * 2).coerceAtMost(LAST_RETRY_MS)
            wake.drainPermits()
        }
    }

    /** A rede ou a permissão mudou: refaz o canal já. */
    fun reconnect() {
        wake.release()
        closeCurrent()
    }

    override fun close() {
        closed = true
        reconnect()
    }

    private fun session() {
        val peer = pairing()?.takeIf { it.usable() } ?: throw IOException("sem emparelhamento válido")
        val upstream = dialer.dial(peer)
        current = upstream
        if (closed) return
        val socket = upstream.socket
        socket.soTimeout = READ_TIMEOUT_MS
        val input = BufferedInputStream(socket.inputStream, 32 * 1024)
        val output = BufferedOutputStream(socket.outputStream, 32 * 1024)
        output.write(VpnHandshake.request(peer, upstream.channel).toByteArray())
        output.flush()
        VpnHandshake.accept(input)
        outgoing.clear()
        publish(VpnStatus(channel = upstream.channel))
        val writer = thread(name = "bindnet-vpn-out") { runCatching { write(output, upstream) }; closeQuietly(socket) }
        try {
            read(input)
        } finally {
            writer.interrupt()
        }
    }

    private fun write(output: BufferedOutputStream, mine: Upstream) {
        var lastPing = 0L
        while (current === mine) {
            val now = System.nanoTime()
            if (now - lastPing > PING_NS) {
                output.write(VpnFrame.ping(now))
                lastPing = now
            }
            val frame = outgoing.poll()
            if (frame == null) {
                output.flush()
                outgoing.poll(PING_NS / 4, TimeUnit.NANOSECONDS)?.let { send(output, it) }
            } else {
                send(output, frame)
            }
        }
    }

    private fun send(output: BufferedOutputStream, frame: ByteArray) {
        output.write(frame)
        traffic.sent.addAndGet(frame.size.toLong())
    }

    private fun read(input: InputStream) {
        val data = DataInputStream(input)
        val buffer = ByteArray(VpnFrame.MAX_PAYLOAD)
        while (true) {
            val length = data.readUnsignedShort()
            val kind = data.readUnsignedByte()
            if (length > buffer.size) throw IOException("resposta inválida do computador")
            data.readFully(buffer, 0, length)
            traffic.received.addAndGet(length + VpnFrame.HEADER.toLong())
            when (kind) {
                VpnFrame.PACKET -> if (Ipv4.valid(buffer, length) && Ipv4.destination(buffer) == VirtualNetwork.local) deliver(buffer, length)
                VpnFrame.STATUS -> ProtocolJson.decodeFromString<Report>(String(buffer, 0, length)).let {
                    publish(status.copy(ready = it.ready, exitIp = it.exitIp, country = it.country, error = it.error))
                }
                VpnFrame.PING -> if (length == 8) publish(status.copy(roundTripMs = (System.nanoTime() - VpnFrame.time(buffer)) / 1_000_000))
            }
        }
    }

    private fun publish(value: VpnStatus) {
        status = value
        onStatus(value)
    }

    private fun closeCurrent() {
        current?.let { closeQuietly(it.socket) }
        current = null
    }

    private companion object {
        const val QUEUE = 512
        const val PING_NS = 15_000_000_000L
        const val STABLE_NS = 60_000_000_000L
        const val READ_TIMEOUT_MS = 45_000
        const val FIRST_RETRY_MS = 1_000L
        const val LAST_RETRY_MS = 20_000L
    }
}
