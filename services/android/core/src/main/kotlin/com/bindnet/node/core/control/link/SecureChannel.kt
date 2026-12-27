package com.bindnet.node.core.control.link

import com.bindnet.node.core.control.Frame
import com.bindnet.node.core.pairing.PairingCrypto
import java.io.BufferedInputStream
import java.io.DataInputStream
import java.io.IOException
import java.net.Socket
import java.net.SocketTimeoutException
import java.nio.ByteBuffer
import java.security.GeneralSecurityException
import java.security.MessageDigest
import java.security.SecureRandom
import java.util.UUID
import javax.crypto.Cipher
import javax.crypto.Mac
import javax.crypto.spec.GCMParameterSpec
import javax.crypto.spec.SecretKeySpec
import org.bouncycastle.crypto.digests.SHA256Digest
import org.bouncycastle.crypto.generators.HKDFBytesGenerator
import org.bouncycastle.crypto.params.HKDFParameters
import org.bouncycastle.math.ec.rfc7748.X25519

/** O que os dois lados sabem de um acordo. */
class ControlSecret(val pairingId: String, val key: ByteArray)

/** O outro lado fechou sem responder: papel trocado, acordo acabado ou outra coisa a atender. */
class HandshakeRefused(message: String) : IOException(message)

/** Ligação cifrada com o computador. Um só leitor e um só escritor de cada vez. */
class SecureChannel private constructor(val wire: Wire, sendKey: ByteArray, receiveKey: ByteArray) {
    private val input = DataInputStream(BufferedInputStream(wire.input, 64 * 1024))
    private val output = wire.output
    private val sending = SecretKeySpec(sendKey, "AES")
    private val receiving = SecretKeySpec(receiveKey, "AES")
    private val encrypt = Cipher.getInstance(CIPHER)
    private val decrypt = Cipher.getInstance(CIPHER)
    private var sent = 0L
    private var received = 0L

    fun write(frame: Frame) {
        val size = 1 + frame.data.size + TAG_BYTES
        if (size > Frame.MAX_SIZE) throw IOException("moldura demasiado grande")
        encrypt.init(Cipher.ENCRYPT_MODE, sending, nonce(sent++))
        val packet = ByteArray(4 + size)
        ByteBuffer.wrap(packet).putInt(size)
        val plain = byteArrayOf(frame.kind.toByte()) + frame.data
        encrypt.doFinal(plain, 0, plain.size, packet, 4)
        output.write(packet)
        output.flush()
    }

    fun read(): Frame {
        val size = input.readInt()
        if (size !in 1 + TAG_BYTES..Frame.MAX_SIZE) throw IOException("moldura inválida")
        val packet = ByteArray(size).also(input::readFully)
        val plain = try {
            decrypt.init(Cipher.DECRYPT_MODE, receiving, nonce(received++))
            decrypt.doFinal(packet)
        } catch (error: GeneralSecurityException) {
            throw IOException("moldura alterada ou fora de ordem", error)
        }
        return Frame(plain[0].toInt() and 0xff, plain.copyOfRange(1, plain.size))
    }

    private fun nonce(counter: Long) = GCMParameterSpec(8 * TAG_BYTES, ByteBuffer.allocate(12).putLong(4, counter).array())

    companion object {
        private const val CIPHER = "AES/GCM/NoPadding"
        private const val TAG_BYTES = 16
        private const val LABEL = "bindnet-control-v1"
        private const val VERSION: Byte = 1
        const val HANDSHAKE_TIMEOUT_MS = 8_000

        /** Aperto de mão de quem liga; issuer: foi este lado que emitiu o emparelhamento. */
        fun dial(socket: Socket, medium: Int, issuer: Boolean, secret: ControlSecret) =
            dial(SocketWire(socket), medium, issuer, secret)

        fun dial(wire: Wire, medium: Int, issuer: Boolean, secret: ControlSecret): SecureChannel {
            wire.timeoutMs = HANDSHAKE_TIMEOUT_MS
            val private = ByteArray(X25519.SCALAR_SIZE).also { X25519.generatePrivateKey(SecureRandom(), it) }
            val public = ByteArray(X25519.POINT_SIZE).also { X25519.generatePublicKey(private, 0, it, 0) }
            val head = "BNRC".toByteArray() + byteArrayOf(VERSION, medium.toByte(), if (issuer) 1 else 0)
            val unsigned = head + idBytes(secret.pairingId) + public
            val request = unsigned + mac(secret.key, "client".toByteArray(), unsigned)
            wire.output.run { write(request); flush() }
            val response = ByteArray(X25519.POINT_SIZE + 32)
            try {
                // Sem buffer: o que vier a seguir já são molduras.
                DataInputStream(wire.input).readFully(response)
            } catch (error: SocketTimeoutException) {
                throw error
            } catch (_: IOException) {
                throw HandshakeRefused("o computador recusou a ligação")
            }
            val peer = response.copyOf(X25519.POINT_SIZE)
            val proof = mac(secret.key, "server".toByteArray(), request, peer)
            if (!MessageDigest.isEqual(proof, response.copyOfRange(X25519.POINT_SIZE, response.size))) {
                throw HandshakeRefused("o outro lado não provou ter a chave deste acordo")
            }
            val keys = deriveKeys(private, peer, secret.key, request + response)
            return SecureChannel(wire, sendKey = keys.copyOf(32), receiveKey = keys.copyOfRange(32, 64))
        }

        private fun deriveKeys(private: ByteArray, peer: ByteArray, key: ByteArray, transcript: ByteArray): ByteArray {
            val shared = ByteArray(X25519.POINT_SIZE)
            if (!X25519.calculateAgreement(private, 0, peer, 0, shared, 0)) throw IOException("chave do outro lado inválida")
            val info = LABEL.toByteArray() + PairingCrypto.sha256(transcript)
            return ByteArray(64).also { keys ->
                HKDFBytesGenerator(SHA256Digest()).run {
                    init(HKDFParameters(shared, key, info))
                    generateBytes(keys, 0, keys.size)
                }
            }
        }

        private fun mac(key: ByteArray, vararg parts: ByteArray): ByteArray = Mac.getInstance("HmacSHA256").run {
            init(SecretKeySpec(key, "HmacSHA256"))
            parts.forEach(::update)
            doFinal()
        }

        private fun idBytes(id: String): ByteArray =
            UUID.fromString(id).let { ByteBuffer.allocate(16).putLong(it.mostSignificantBits).putLong(it.leastSignificantBits).array() }
    }
}
