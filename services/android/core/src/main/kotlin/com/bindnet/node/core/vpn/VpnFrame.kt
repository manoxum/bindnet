package com.bindnet.node.core.vpn

import com.bindnet.node.core.Channel
import com.bindnet.node.core.pairing.Pairing
import com.bindnet.node.core.pairing.PairingCrypto
import com.bindnet.node.core.peer.PeerException
import com.bindnet.node.core.tunnel.Ipv4
import java.io.IOException
import java.io.InputStream
import java.nio.ByteBuffer

/** Molduras do canal da VPN (services/vpn-egress/internal/mobile/frame.go). */
object VpnFrame {
    const val PACKET = 0
    const val STATUS = 1
    const val PING = 2
    const val HEADER = 3
    const val MAX_PAYLOAD = 2048

    fun encode(kind: Int, payload: ByteArray, length: Int = payload.size): ByteArray {
        val frame = ByteArray(HEADER + length)
        Ipv4.put16(frame, 0, length)
        frame[2] = kind.toByte()
        payload.copyInto(frame, HEADER, 0, length)
        return frame
    }

    fun ping(time: Long): ByteArray = encode(PING, ByteBuffer.allocate(8).putLong(time).array())

    fun time(payload: ByteArray): Long = ByteBuffer.wrap(payload).long
}

/** Abertura do canal: um pedido HTTP assinado que muda de protocolo. */
object VpnHandshake {
    private const val PROTOCOL = "bindnet-vpn"
    private const val MAX_HEAD = 16 * 1024

    fun request(pairing: Pairing, channel: String, now: Long = System.currentTimeMillis() / 1000): String {
        val signature = PairingCrypto.sign(pairing.sharedKey, "GET", "/api/mesh/pairing/${pairing.id}/vpn", now, ByteArray(0))
        return "GET /_bindnet/pairing/${pairing.id}/vpn HTTP/1.1\r\nHost: ${Channel.serviceHost(channel)}\r\nConnection: Upgrade\r\nUpgrade: $PROTOCOL\r\n" +
            "${PairingCrypto.HEADER_ID}: ${pairing.id}\r\n${PairingCrypto.HEADER_TIMESTAMP}: $now\r\n${PairingCrypto.HEADER_SIGNATURE}: $signature\r\n\r\n"
    }

    /** Lê a resposta; uma recusa vira erro com o motivo dito pelo computador. */
    fun accept(input: InputStream) {
        val head = StringBuilder()
        while (!head.endsWith("\r\n\r\n")) {
            val byte = input.read()
            if (byte < 0 || head.length > MAX_HEAD) throw IOException("resposta inválida do computador")
            head.append(byte.toChar())
        }
        val lines = head.split("\r\n")
        val code = lines[0].split(' ').getOrNull(1)?.toIntOrNull() ?: 0
        if (code == 101) return
        val length = lines.firstOrNull { it.startsWith("content-length:", ignoreCase = true) }?.substringAfter(':')?.trim()?.toIntOrNull() ?: 0
        val body = ByteArray(length.coerceIn(0, 1024))
        var read = 0
        while (read < body.size) read += input.read(body, read, body.size - read).also { if (it < 0) throw IOException("HTTP $code") }
        val reason = String(body).trim().takeUnless { it.isEmpty() || it.startsWith("<") }
        throw PeerException(code, reason ?: if (code == 404) OLD_SERVER else "o computador respondeu HTTP $code")
    }

    const val OLD_SERVER = "O Bindnet deste computador ainda não tem VPN para celulares. Atualize-o."
}
