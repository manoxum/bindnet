package com.bindnet.node.core.control

import com.bindnet.node.core.OutsideNetwork
import com.bindnet.node.core.ProtocolJson
import com.bindnet.node.core.closeQuietly
import java.io.IOException
import java.net.InetAddress
import java.net.InetSocketAddress
import java.net.Socket
import java.util.Timer
import kotlin.concurrent.schedule
import kotlin.concurrent.thread
import kotlinx.serialization.encodeToString

/** Um canal ligado, como se mostra a quem usa. */
data class LinkInfo(val medium: Medium, val host: String, val millis: Double?, val active: Boolean)

/** O que chega do computador; chamado nas threads dos canais. */
interface ControlListener {
    /** Entrou, saiu ou mudou de medida um canal. */
    fun onLinks(links: List<LinkInfo>)
    fun onGreeting(greeting: Greeting)
    fun onFrame(frame: Frame)
}

/**
 * Ligação de controle ao computador por todos os endereços ao mesmo tempo: os do
 * emparelhamento, os que ele anuncia e o cabo USB (`adb reverse` põe o computador em
 * 127.0.0.1). Cada endereço volta a ligar-se sozinho até close().
 */
class ControlSession(
    private val secret: ControlSecret,
    /** null: não se sabe quem emitiu o emparelhamento; experimentam-se os dois papéis. */
    issuer: Boolean?,
    hosts: List<String>,
    private val greeting: Greeting,
    private val outside: OutsideNetwork,
    private val listener: ControlListener,
    private val port: Int = PORT,
    /** Fluxo Bluetooth até ao endereço dado, ainda por ligar; null sem Bluetooth. */
    private val bluetooth: ((String) -> Wire)? = null,
) : AutoCloseable {
    private val links = LinkSet<ControlLink>()
    private val known = mutableSetOf<String>()
    private val dialing = mutableSetOf<Wire>()
    private val lock = Object()
    @Volatile private var role = issuer
    @Volatile private var closed = false
    private var round = 0

    init {
        follow(Medium.USB, LOOPBACK)
        hosts.forEach { follow(Medium.NETWORK, it) }
        thread(name = "bindnet-control-links", isDaemon = true) { watch() }
    }

    /** false se não há canal: não vale a pena guardar movimentos para depois. */
    fun send(frame: Frame): Boolean = !closed && links.send(frame)

    /** A rede mudou: tenta já todos os endereços. */
    fun retryNow() = synchronized(lock) {
        round++
        lock.notifyAll()
    }

    /** Larga o que estiver premido e fecha. */
    override fun close() {
        synchronized(lock) {
            if (closed) return
            links.send(Frame(Frame.LEAVE))
            closed = true
            lock.notifyAll()
        }
        links.all().forEach { it.finish() }
        // Fechar um socket a meio de ligar interrompe-o; nunca na thread de quem chama.
        thread(name = "bindnet-control-end", isDaemon = true) { synchronized(lock) { dialing.toList() }.forEach(::closeQuietly) }
    }

    private fun follow(medium: Medium, host: String) {
        synchronized(lock) { if (closed || known.size >= MAX_HOSTS || !known.add(host)) return }
        thread(name = "bindnet-control-$host", isDaemon = true) {
            var failures = 0
            while (!closed) {
                val seen = synchronized(lock) { round }
                val link = runCatching { open(medium, host) }.getOrNull()
                failures = if (link == null) failures + 1 else 0
                link?.let(::serve)
                pause(seen, if (medium == Medium.USB || failures < QUICK_TRIES) QUICK_RETRY_MS else SLOW_RETRY_MS)
            }
        }
    }

    private fun pause(seen: Int, millis: Long) = synchronized(lock) {
        if (!closed && round == seen) lock.wait(millis)
    }

    private fun serve(link: ControlLink) {
        links.add(link)
        // Fechou-se entretanto: este canal já não entrou no fim dos outros.
        if (closed) link.close()
        report()
        link.run(::receive)
        links.remove(link)
        report()
    }

    private fun receive(frame: Frame) {
        when (frame.kind) {
            Frame.HELLO -> greet(frame)
            Frame.OFFER -> refuseFile(frame)
            else -> if (!closed) listener.onFrame(frame)
        }
    }

    /** Os ficheiros têm o seu próprio caminho neste app; sem resposta o computador ficava à espera. */
    private fun refuseFile(frame: Frame) {
        val offer = runCatching { ProtocolJson.decodeFromString<FileAnswer>(String(frame.data)) }.getOrNull() ?: return
        val answer = FileAnswer(offer.id, "este celular recebe ficheiros em «Ficheiros», no app")
        send(Frame(Frame.ANSWER, ProtocolJson.encodeToString(answer).toByteArray()))
    }

    private fun greet(frame: Frame) {
        val peer = runCatching { ProtocolJson.decodeFromString<Greeting>(String(frame.data)) }.getOrNull()
            ?: throw IOException("apresentação inválida")
        listener.onGreeting(peer)
        peer.addresses.orEmpty().mapNotNull(::announcedHost).forEach { follow(Medium.NETWORK, it) }
        if (bluetooth != null && deviceAddress.matches(peer.bluetooth)) follow(Medium.BLUETOOTH, peer.bluetooth.uppercase())
    }

    private fun open(medium: Medium, host: String): ControlLink {
        // Com o papel por saber, o computador recusa o errado sem responder.
        val roles = role?.let(::listOf) ?: listOf(true, false)
        var refusal: IOException? = null
        for (issuer in roles) {
            try {
                return dial(medium, host, issuer).also { role = issuer }
            } catch (error: HandshakeRefused) {
                refusal = error
            }
        }
        throw checkNotNull(refusal)
    }

    private fun dial(medium: Medium, host: String, issuer: Boolean): ControlLink {
        val wire = wireTo(medium, host)
        // O Bluetooth não tem prazo de leitura: sem isto, um computador calado prendia a
        // tentativa para sempre e o canal nunca mais era experimentado.
        val patience = if (medium != Medium.BLUETOOTH) null else {
            Timer("bindnet-control-patience", true).apply { schedule(HANDSHAKE_MS) { closeQuietly(wire) } }
        }
        try {
            synchronized(lock) {
                if (closed) throw IOException("sessão fechada")
                dialing += wire
            }
            wire.connect()
            val channel = SecureChannel.dial(wire, medium.code, issuer, secret)
            channel.write(Frame(Frame.HELLO, ProtocolJson.encodeToString(greeting).toByteArray()))
            val hello = channel.read()
            if (hello.kind != Frame.HELLO) throw IOException("o computador não se apresentou")
            greet(hello)
            return ControlLink(channel, medium, host)
        } catch (error: Exception) {
            closeQuietly(wire)
            throw error
        } finally {
            patience?.cancel()
            synchronized(lock) { dialing -= wire }
        }
    }

    private fun wireTo(medium: Medium, host: String): Wire {
        if (medium == Medium.BLUETOOTH) return checkNotNull(bluetooth)(host)
        val address = if (medium == Medium.USB) InetAddress.getByName(LOOPBACK) else outside.resolve(host).first()
        val socket = if (medium == Medium.USB) Socket() else outside.tcpSocket(address)
        return SocketWire(socket, InetSocketAddress(address, port), CONNECT_TIMEOUT_MS)
    }

    /** As latências mudam sem mais nada acontecer. */
    private fun watch() {
        while (!closed) {
            report()
            Thread.sleep(REPORT_EVERY_MS)
        }
    }

    private fun report() {
        if (closed) return
        val active = links.choose()
        listener.onLinks(links.all().map { LinkInfo(it.medium, it.host, it.millis, it === active) }.sortedByDescending { it.active })
    }

    companion object {
        const val PORT = 8533
        private const val LOOPBACK = "127.0.0.1"
        private const val MAX_HOSTS = 18
        private val deviceAddress = Regex("^([0-9A-Fa-f]{2}:){5}[0-9A-Fa-f]{2}$")
        private const val HANDSHAKE_MS = 15_000L
        private const val CONNECT_TIMEOUT_MS = 2_500
        private const val QUICK_TRIES = 4
        private const val QUICK_RETRY_MS = 3_000L
        private const val SLOW_RETRY_MS = 10_000L
        private const val REPORT_EVERY_MS = 1_000L
        private val address = Regex("^[0-9]{1,3}(\\.[0-9]{1,3}){3}$|^[0-9a-fA-F:]*:[0-9a-fA-F:.]*$")

        /** Só endereços literais, com ou sem porta; o próprio celular não conta. */
        internal fun announcedHost(value: String): String? {
            val host = when {
                value.startsWith('[') -> value.substringAfter('[').substringBefore(']')
                value.count { it == ':' } == 1 -> value.substringBefore(':')
                else -> value
            }
            if (!address.matches(host)) return null
            return host.takeUnless { runCatching { InetAddress.getByName(it) }.getOrNull()?.let { ip -> ip.isLoopbackAddress || ip.isAnyLocalAddress } ?: true }
        }
    }
}
