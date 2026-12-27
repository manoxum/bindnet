package com.bindnet.node.core.control.link

import com.bindnet.node.core.control.Frame
import com.bindnet.node.core.control.Greeting
import com.bindnet.node.core.pairing.PairingCrypto
import com.bindnet.node.core.pairing.ProtocolJson
import com.bindnet.node.core.pairing.accept
import com.bindnet.node.core.pairing.hexToBytes
import com.bindnet.node.core.pairing.toHex
import com.bindnet.node.core.tunnel.OutsideNetwork
import java.io.DataInputStream
import java.net.DatagramSocket
import java.net.InetAddress
import java.net.ServerSocket
import java.net.Socket
import java.nio.ByteBuffer
import java.util.concurrent.LinkedBlockingQueue
import java.util.concurrent.TimeUnit
import javax.crypto.Cipher
import javax.crypto.Mac
import javax.crypto.spec.GCMParameterSpec
import javax.crypto.spec.SecretKeySpec
import kotlin.concurrent.thread
import kotlinx.serialization.encodeToString
import org.bouncycastle.math.ec.rfc7748.X25519

/**
 * O lado do computador escrito a partir da especificação, sem usar SecureChannel:
 * atende em 127.0.0.1, confere o pedido e guarda as molduras que chegam.
 */
class FakeComputer(private val key: ByteArray, private val issuer: Boolean, private val addresses: List<String> = emptyList(), private val hello: Boolean = true, private val bluetooth: String = "") : AutoCloseable {
    private val server = ServerSocket(0, 50, InetAddress.getByName("127.0.0.1"))
    val port: Int get() = server.localPort
    val frames = LinkedBlockingQueue<Frame>()
    val requests = LinkedBlockingQueue<ByteArray>()
    val clients = LinkedBlockingQueue<Client>()

    init {
        thread(isDaemon = true) { while (!server.isClosed) runCatching { server.accept() }.getOrNull()?.let { thread(isDaemon = true) { runCatching { serve(it) }; it.close() } } }
    }

    inner class Client(val socket: Socket, val medium: Int, private val sending: ByteArray, private val receiving: ByteArray) {
        private var sent = 0L
        private var received = 0L

        @Synchronized fun send(frame: Frame) {
            val sealed = gcm(Cipher.ENCRYPT_MODE, sending, sent++).doFinal(byteArrayOf(frame.kind.toByte()) + frame.data)
            socket.getOutputStream().write(ByteBuffer.allocate(4 + sealed.size).putInt(sealed.size).put(sealed).array())
        }

        fun read(input: DataInputStream): Frame {
            val sealed = ByteArray(input.readInt()).also(input::readFully)
            val plain = gcm(Cipher.DECRYPT_MODE, receiving, received++).doFinal(sealed)
            return Frame(plain[0].toInt(), plain.copyOfRange(1, plain.size))
        }
    }

    private fun serve(socket: Socket) {
        val input = DataInputStream(socket.getInputStream())
        val request = ByteArray(87).also(input::readFully)
        requests += request
        if (String(request, 0, 4) != "BNRC" || request[4] != 1.toByte()) return
        if (!hmac(key, "client".toByteArray() + request.copyOf(55)).contentEquals(request.copyOfRange(55, 87))) return
        if (request[6] == (if (issuer) 1 else 0).toByte()) return
        val keys = PairingCrypto.newKeyPair()
        val public = keys.publicHex.hexToBytes()
        val response = public + hmac(key, "server".toByteArray() + request + public)
        socket.getOutputStream().write(response)
        val shared = ByteArray(32).also { X25519.calculateAgreement(keys.privateHex.hexToBytes(), 0, request, 23, it, 0) }
        // HKDF escrito à mão: extrair com sal K e expandir em dois blocos.
        val info = "bindnet-control-v1".toByteArray() + PairingCrypto.sha256(request + response)
        val extracted = hmac(key, shared)
        val first = hmac(extracted, info + 1)
        val second = hmac(extracted, first + info + 2)
        val client = Client(socket, request[5].toInt(), sending = second, receiving = first)
        client.send(if (hello) Frame(Frame.HELLO, ProtocolJson.encodeToString(Greeting("PC", "linux", 1920, 1080, true, addresses, bluetooth)).toByteArray()) else Frame.motion(1f, 1f))
        clients += client
        while (true) {
            val frame = client.read(input)
            if (frame.kind == Frame.PING) client.send(Frame(Frame.PONG, frame.data)) else frames += frame
        }
    }

    /** Próxima moldura que interessa; as de estado vazias são normais. */
    fun next(kind: Int): Frame {
        val until = System.nanoTime() + TimeUnit.SECONDS.toNanos(5)
        while (true) {
            val frame = frames.poll(until - System.nanoTime(), TimeUnit.NANOSECONDS) ?: error("a moldura $kind não chegou")
            if (frame.kind == kind) return frame
        }
    }

    override fun close() = server.close()

    private fun gcm(mode: Int, key: ByteArray, counter: Long) = Cipher.getInstance("AES/GCM/NoPadding").apply {
        init(mode, SecretKeySpec(key, "AES"), GCMParameterSpec(128, ByteArray(4) + ByteBuffer.allocate(8).putLong(counter).array()))
    }

    companion object {
        const val PAIRING = "11111111-2222-4333-8444-555555555555"

        fun hmac(key: ByteArray, data: ByteArray): ByteArray =
            Mac.getInstance("HmacSHA256").run { init(SecretKeySpec(key, "HmacSHA256")); doFinal(data) }
    }
}

/** Rede de teste: os endereços «do computador» são todos o próprio computador. */
object LoopbackNetwork : OutsideNetwork {
    override fun tcpSocket(destination: InetAddress) = Socket()
    override fun udpSocket(destination: InetAddress) = DatagramSocket()
    override fun dnsServers(): List<InetAddress> = emptyList()
    override fun resolve(host: String): List<InetAddress> = InetAddress.getAllByName(host).toList()
}

fun ByteArray.hex() = toHex()
