package com.bindnet.node.core.tunnel

import java.util.concurrent.ArrayBlockingQueue
import java.util.concurrent.ThreadPoolExecutor
import java.util.concurrent.TimeUnit

/** Interface do túnel: um pacote IP por leitura/escrita; read devolve -1 no fim. */
interface PacketDevice {
    fun read(buffer: ByteArray): Int
    fun write(packet: ByteArray, length: Int)
}

/** Ligação de uma app a um IP virtual, vista pelo proxy local. */
data class Flow(val sourcePort: Int, val address: Int, val port: Int)

/**
 * Liga o túnel ao proxy local sem um stack TCP próprio: cada segmento de uma
 * app para um IP virtual é reescrito para parecer vir de PEER e ir para a porta
 * onde o proxy escuta, e devolvido ao túnel. Quem termina o TCP é o kernel; as
 * respostas do proxy voltam ao túnel e recebem os endereços originais.
 */
class TunEngine(
    private val device: PacketDevice,
    private val dns: DnsResponder,
    private val proxyPort: Int,
    /** Destino dos pacotes para fora da rede virtual (só com a VPN do servidor). */
    private val outside: ((ByteArray, Int) -> Unit)? = null,
) {
    private val flows = FlowTable()
    private val dnsPool = ThreadPoolExecutor(2, 16, 30, TimeUnit.SECONDS, ArrayBlockingQueue(256), ThreadPoolExecutor.DiscardPolicy())

    /** Fluxo de uma ligação aceite pelo proxy (pela porta com que PEER aparece). */
    fun flowOf(peerPort: Int): Flow? = flows.byPort(peerPort)

    /** Corre até o túnel fechar. */
    fun run() {
        val buffer = ByteArray(32 * 1024)
        try {
            while (true) {
                val length = device.read(buffer)
                if (length < 0) return
                if (Ipv4.valid(buffer, length)) handle(buffer)
            }
        } finally {
            dnsPool.shutdownNow()
        }
    }

    private fun handle(packet: ByteArray) {
        if (Ipv4.source(packet) != VirtualNetwork.local) return
        if (!VirtualNetwork.contains(Ipv4.destination(packet))) {
            outside?.invoke(packet, Ipv4.u16(packet, 2))
            return
        }
        when (Ipv4.protocol(packet)) {
            Ipv4.TCP -> tcp(packet)
            Ipv4.UDP -> udp(packet)
        }
    }

    private fun tcp(packet: ByteArray) {
        val at = Ipv4.headerLength(packet)
        val sourcePort = Ipv4.u16(packet, at)
        val destinationPort = Ipv4.u16(packet, at + 2)
        val destination = Ipv4.destination(packet)
        if (destination == VirtualNetwork.peer) {
            val flow = flows.byPort(destinationPort)
            if (sourcePort != proxyPort || flow == null) return reset(packet)
            Ipv4.rewriteTcp(packet, flow.address, flow.port, VirtualNetwork.local, flow.sourcePort)
            return write(packet)
        }
        val flow = Flow(sourcePort, destination, destinationPort)
        val opening = packet[at + 13].toInt() and (Ipv4.SYN or Ipv4.ACK) == Ipv4.SYN
        val natPort = (if (opening && serves(flow)) flows.open(flow) else flows.portOf(flow)) ?: return reset(packet)
        Ipv4.rewriteTcp(packet, VirtualNetwork.peer, natPort, VirtualNetwork.local, proxyPort)
        write(packet)
    }

    private fun serves(flow: Flow) =
        if (flow.address == VirtualNetwork.dns) flow.port == 53 else flow.port == 443 || flow.port == 80

    private fun udp(packet: ByteArray) {
        val at = Ipv4.headerLength(packet)
        if (Ipv4.destination(packet) != VirtualNetwork.dns || Ipv4.u16(packet, at + 2) != 53) return
        val request = packet.copyOf(Ipv4.u16(packet, 2))
        val query = request.copyOfRange(at + 8, request.size)
        dnsPool.execute {
            val answer = dns.respond(query) ?: return@execute
            val reply = Ipv4.udpReply(request, answer)
            runCatching { device.write(reply, reply.size) }
        }
    }

    private fun reset(packet: ByteArray) {
        val flags = packet[Ipv4.headerLength(packet) + 13].toInt()
        if (flags and Ipv4.RST == 0) Ipv4.tcpReset(packet).let { device.write(it, it.size) }
    }

    private fun write(packet: ByteArray) = device.write(packet, Ipv4.u16(packet, 2))
}

/** Tradução fluxo <-> porta. Quando enche, sai o fluxo há mais tempo parado. */
class FlowTable(private val capacity: Int = 16384) {
    private val ports = object : LinkedHashMap<Flow, Int>(256, 0.75f, true) {
        override fun removeEldestEntry(eldest: Map.Entry<Flow, Int>): Boolean {
            if (size <= capacity) return false
            flows.remove(eldest.value)
            return true
        }
    }
    private val flows = HashMap<Int, Flow>()
    private var next = FIRST_PORT

    @Synchronized
    fun open(flow: Flow): Int = ports[flow] ?: run {
        while (flows.containsKey(next)) advance()
        next.also {
            flows[it] = flow
            ports[flow] = it
            advance()
        }
    }

    @Synchronized
    fun portOf(flow: Flow): Int? = ports[flow]

    @Synchronized
    fun byPort(port: Int): Flow? = flows[port]?.also { ports[it] }

    private fun advance() {
        next = if (next == LAST_PORT) FIRST_PORT else next + 1
    }

    private companion object {
        const val FIRST_PORT = 1024
        const val LAST_PORT = 65535
    }
}
