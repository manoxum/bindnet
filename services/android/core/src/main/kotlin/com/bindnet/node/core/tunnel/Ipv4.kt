package com.bindnet.node.core.tunnel

import java.io.InputStream

/**
 * Leitura e alteração de pacotes IPv4 no próprio buffer. Só o que o túnel
 * precisa: endereços, portas, somas de verificação, e as respostas UDP e RST.
 */
object Ipv4 {
    const val TCP = 6
    const val UDP = 17
    const val FIN = 0x01
    const val SYN = 0x02
    const val RST = 0x04
    const val ACK = 0x10

    fun parse(address: String): Int = address.split('.').fold(0) { sum, part -> (sum shl 8) or part.toInt() }

    fun format(address: Int): String = (24 downTo 0 step 8).joinToString(".") { (address ushr it and 0xff).toString() }

    fun u16(b: ByteArray, at: Int): Int = (b[at].toInt() and 0xff shl 8) or (b[at + 1].toInt() and 0xff)

    fun i32(b: ByteArray, at: Int): Int = (u16(b, at) shl 16) or u16(b, at + 2)

    fun put16(b: ByteArray, at: Int, value: Int) {
        b[at] = (value ushr 8).toByte()
        b[at + 1] = value.toByte()
    }

    fun put32(b: ByteArray, at: Int, value: Int) {
        put16(b, at, value ushr 16)
        put16(b, at + 2, value)
    }

    fun headerLength(b: ByteArray): Int = (b[0].toInt() and 0x0f) * 4
    fun protocol(b: ByteArray): Int = b[9].toInt() and 0xff
    fun source(b: ByteArray): Int = i32(b, 12)
    fun destination(b: ByteArray): Int = i32(b, 16)

    /** Pacote IPv4 inteiro e não fragmentado, com o cabeçalho de transporte. */
    fun valid(b: ByteArray, length: Int): Boolean {
        if (length < 20 || b[0].toInt() ushr 4 and 0x0f != 4) return false
        val header = headerLength(b)
        val total = u16(b, 2)
        if (header < 20 || total > length || u16(b, 6) and 0x3fff != 0) return false
        return total >= header + if (protocol(b) == TCP) 20 else 8
    }

    /** Troca origem e destino de um segmento TCP e recalcula as somas. */
    fun rewriteTcp(b: ByteArray, source: Int, sourcePort: Int, destination: Int, destinationPort: Int) {
        val tcp = headerLength(b)
        put32(b, 12, source)
        put32(b, 16, destination)
        put16(b, tcp, sourcePort)
        put16(b, tcp + 2, destinationPort)
        checksums(b, u16(b, 2), tcp + 16)
    }

    /** Resposta UDP a um pedido recebido (origem e destino invertidos). */
    fun udpReply(request: ByteArray, payload: ByteArray): ByteArray {
        val udp = headerLength(request)
        val packet = header(UDP, destination(request), source(request), 28 + payload.size)
        put16(packet, 20, u16(request, udp + 2))
        put16(packet, 22, u16(request, udp))
        put16(packet, 24, 8 + payload.size)
        payload.copyInto(packet, 28)
        checksums(packet, packet.size, 26)
        return packet
    }

    /** RST a um segmento que não tem quem o atenda. */
    fun tcpReset(request: ByteArray): ByteArray {
        val tcp = headerLength(request)
        val flags = request[tcp + 13].toInt()
        val packet = header(TCP, destination(request), source(request), 40)
        put16(packet, 20, u16(request, tcp + 2))
        put16(packet, 22, u16(request, tcp))
        packet[32] = 0x50
        if (flags and ACK != 0) {
            put32(packet, 24, i32(request, tcp + 8))
            packet[33] = RST.toByte()
        } else {
            val data = u16(request, 2) - tcp - (request[tcp + 12].toInt() ushr 4 and 0x0f) * 4
            val consumed = data + (if (flags and SYN != 0) 1 else 0) + (if (flags and FIN != 0) 1 else 0)
            put32(packet, 28, i32(request, tcp + 4) + consumed)
            packet[33] = (RST or ACK).toByte()
        }
        checksums(packet, packet.size, 36)
        return packet
    }

    private fun header(protocol: Int, source: Int, destination: Int, total: Int): ByteArray {
        val packet = ByteArray(total)
        packet[0] = 0x45
        put16(packet, 2, total)
        put16(packet, 6, 0x4000)
        packet[8] = 64
        packet[9] = protocol.toByte()
        put32(packet, 12, source)
        put32(packet, 16, destination)
        return packet
    }

    private fun checksums(b: ByteArray, total: Int, transportChecksumAt: Int) {
        val header = headerLength(b)
        put16(b, 10, 0)
        put16(b, 10, fold(sum(b, 0, header)))
        put16(b, transportChecksumAt, 0)
        val pseudo = sum(b, 12, 20) + protocol(b) + (total - header)
        val value = fold(pseudo + sum(b, header, total))
        // Em UDP, zero quer dizer "sem soma".
        put16(b, transportChecksumAt, if (value == 0 && protocol(b) == UDP) 0xffff else value)
    }

    private fun sum(b: ByteArray, from: Int, to: Int): Long {
        var sum = 0L
        var at = from
        while (at + 1 < to) {
            sum += u16(b, at)
            at += 2
        }
        if (at < to) sum += (b[at].toInt() and 0xff shl 8)
        return sum
    }

    private fun fold(value: Long): Int {
        var sum = value
        while (sum ushr 16 != 0L) sum = (sum and 0xffff) + (sum ushr 16)
        return sum.toInt().inv() and 0xffff
    }
}

/** InputStream.readNBytes só existe a partir do Android 13. */
fun InputStream.readNBytesCompat(limit: Int): ByteArray {
    val buffer = ByteArray(limit)
    var size = 0
    while (size < limit) {
        val read = read(buffer, size, limit - size)
        if (read < 0) break
        size += read
    }
    return buffer.copyOf(size)
}
