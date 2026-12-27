package com.bindnet.node.core.tunnel

import java.io.DataInputStream
import java.net.DatagramPacket
import java.net.DatagramSocket
import java.net.InetAddress
import java.net.InetSocketAddress
import java.net.Socket

/** Abre sockets fora do túnel (no Android: protect + rede em uso). */
interface OutsideNetwork {
    fun tcpSocket(destination: InetAddress): Socket
    fun udpSocket(destination: InetAddress): DatagramSocket
    fun dnsServers(): List<InetAddress>
    fun resolve(host: String): List<InetAddress>
}

/** DNS público através do túnel: com a VPN do servidor nada sai pela rede local. */
object TunnelledDns : OutsideNetwork {
    override fun tcpSocket(destination: InetAddress) = Socket()
    override fun udpSocket(destination: InetAddress) = DatagramSocket()
    override fun dnsServers(): List<InetAddress> = listOf("1.1.1.1", "8.8.8.8").map(InetAddress::getByName)
    override fun resolve(host: String): List<InetAddress> = InetAddress.getAllByName(host).toList()
}

/** Encaminha consultas para os servidores DNS da rede em uso, por ordem. */
class DnsForwarder(private val outside: OutsideNetwork, private val port: Int = 53) {
    fun forward(query: ByteArray, tcp: Boolean): ByteArray? {
        for (server in outside.dnsServers()) {
            val answer = runCatching { if (tcp) overTcp(server, query) else overUdp(server, query) }.getOrNull()
            if (answer != null) return answer
        }
        return null
    }

    private fun overUdp(server: InetAddress, query: ByteArray): ByteArray = outside.udpSocket(server).use { socket ->
        socket.soTimeout = TIMEOUT_MS
        socket.connect(InetSocketAddress(server, port))
        socket.send(DatagramPacket(query, query.size))
        val packet = DatagramPacket(ByteArray(4096), 4096)
        do socket.receive(packet) while (packet.length < 12 || Ipv4.u16(packet.data, 0) != Ipv4.u16(query, 0))
        packet.data.copyOf(packet.length)
    }

    private fun overTcp(server: InetAddress, query: ByteArray): ByteArray = outside.tcpSocket(server).use { socket ->
        socket.soTimeout = TIMEOUT_MS
        socket.connect(InetSocketAddress(server, port), TIMEOUT_MS)
        socket.getOutputStream().write(frame(query))
        readFrame(DataInputStream(socket.getInputStream()))
    }

    companion object {
        private const val TIMEOUT_MS = 3000

        /** DNS sobre TCP: cada mensagem leva o tamanho à frente. */
        fun frame(message: ByteArray): ByteArray {
            val framed = ByteArray(message.size + 2)
            Ipv4.put16(framed, 0, message.size)
            message.copyInto(framed, 2)
            return framed
        }

        fun readFrame(input: DataInputStream): ByteArray = ByteArray(input.readUnsignedShort()).also(input::readFully)
    }
}
