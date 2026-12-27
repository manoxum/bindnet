package com.bindnet.node.core.pairing

import java.security.MessageDigest
import java.security.SecureRandom
import javax.crypto.Mac
import javax.crypto.spec.SecretKeySpec
import kotlin.math.abs
import org.bouncycastle.math.ec.rfc7748.X25519

/**
 * Criptografia do emparelhamento, igual à do backend
 * (services/backend/internal/pairing/crypto.go). Os vetores de teste são
 * partilhados com o Go: qualquer mudança aqui quebra o protocolo.
 */
object PairingCrypto {
    const val HEADER_ID = "X-Bindnet-Pairing-Id"
    const val HEADER_TIMESTAMP = "X-Bindnet-Timestamp"
    const val HEADER_SIGNATURE = "X-Bindnet-Signature"
    const val HEADER_TOKEN = "X-Bindnet-Pairing"
    const val RESPONSE_METHOD = "RESPONSE"
    private const val WINDOW_SECONDS = 300L

    data class KeyPair(val privateHex: String, val publicHex: String)

    fun newKeyPair(random: SecureRandom = SecureRandom()): KeyPair {
        val private = ByteArray(X25519.SCALAR_SIZE)
        val public = ByteArray(X25519.POINT_SIZE)
        X25519.generatePrivateKey(random, private)
        X25519.generatePublicKey(private, 0, public, 0)
        return KeyPair(private.toHex(), public.toHex())
    }

    fun deriveSharedKey(privateHex: String, peerPublicHex: String): String {
        val private = privateHex.hexToBytes()
        val peer = peerPublicHex.hexToBytes()
        require(private.size == X25519.SCALAR_SIZE && peer.size == X25519.POINT_SIZE) { "chave pública do outro Bindnet inválida" }
        val secret = ByteArray(X25519.POINT_SIZE)
        require(X25519.calculateAgreement(private, 0, peer, 0, secret, 0)) { "chave pública do outro Bindnet inválida" }
        return sha256("bindnet-pairing-v1:".toByteArray() + secret).toHex()
    }

    fun sign(keyHex: String, method: String, path: String, timestamp: Long, body: ByteArray): String =
        mac(keyHex, method, path, timestamp.toString(), sha256(body).toHex())

    /** Confere a assinatura e a janela de tempo; devolve o motivo da recusa ou null. */
    fun verify(keyHex: String, method: String, path: String, timestamp: String?, signature: String?, body: ByteArray, now: Long): String? {
        val at = timestamp?.toLongOrNull() ?: return "resposta sem assinatura"
        if (abs(now - at) > WINDOW_SECONDS) return "assinatura fora da janela de tempo (relógios desacertados?)"
        val expected = sign(keyHex, method, path, at, body).toByteArray()
        return if (MessageDigest.isEqual(expected, signature.orEmpty().toByteArray())) null else "assinatura inválida"
    }

    /** Valor de X-Bindnet-Pairing; só pode seguir sobre TLS verificado. */
    fun token(id: String, sharedKey: String): String = id + "." + mac(sharedKey, "http-token", id).take(48)

    /** Código de 6 dígitos que tem de ser igual no painel do computador. */
    fun verificationCode(publicA: String, publicB: String): String {
        val sum = sha256(listOf(publicA, publicB).sorted().joinToString(":").toByteArray())
        val value = ((sum[0].toInt() and 0xff shl 16) or (sum[1].toInt() and 0xff shl 8) or (sum[2].toInt() and 0xff)) % 1_000_000
        return "%03d %03d".format(value / 1000, value % 1000)
    }

    fun sha256(data: ByteArray): ByteArray = MessageDigest.getInstance("SHA-256").digest(data)

    private fun mac(keyHex: String, vararg parts: String): String {
        val mac = Mac.getInstance("HmacSHA256")
        mac.init(SecretKeySpec(keyHex.hexToBytes(), "HmacSHA256"))
        return mac.doFinal(parts.joinToString("\n").toByteArray()).toHex()
    }
}

fun ByteArray.toHex(): String = joinToString("") { "%02x".format(it.toInt() and 0xff) }

fun String.hexToBytes(): ByteArray {
    require(length % 2 == 0) { "hexadecimal inválido" }
    return ByteArray(length / 2) { substring(it * 2, it * 2 + 2).toInt(16).toByte() }
}
