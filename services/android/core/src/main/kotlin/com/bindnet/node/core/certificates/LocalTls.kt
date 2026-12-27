package com.bindnet.node.core.certificates

import java.security.KeyPairGenerator
import java.security.KeyStore
import java.security.PublicKey
import java.security.cert.X509Certificate
import java.security.spec.ECGenParameterSpec
import java.time.Duration
import java.time.Instant
import java.util.concurrent.ConcurrentHashMap
import javax.net.ssl.KeyManagerFactory
import javax.net.ssl.SSLContext
import javax.net.ssl.SSLSocketFactory

/**
 * TLS do lado das apps: um certificado por nome, com chave deste celular e
 * assinado pela AC do computador. É a mesma AC do hotspot dele: uma só para
 * instalar, e quem já a tinha não precisa de fazer nada.
 */
class LocalTls(private val issue: (name: String, key: PublicKey) -> List<X509Certificate>) {
    private class Entry(val factory: SSLSocketFactory, val expires: Instant)

    private val leafKeys = KeyPairGenerator.getInstance("EC").apply { initialize(ECGenParameterSpec("secp256r1")) }.generateKeyPair()
    private val entries = ConcurrentHashMap<String, Lazy<Entry>>()

    /** Pede o certificado ao computador na primeira vez; uma falha não fica guardada. */
    fun factoryFor(name: String): SSLSocketFactory {
        if (entries.size > MAX_NAMES) entries.clear()
        val entry = entries.getOrPut(name) { lazy { build(name) } }.value
        if (Instant.now().isBefore(entry.expires)) return entry.factory
        entries.remove(name)
        return factoryFor(name)
    }

    private fun build(name: String): Entry {
        val chain = issue(name, leafKeys.public)
        val password = CharArray(0)
        val store = KeyStore.getInstance("PKCS12").apply {
            load(null, password)
            setKeyEntry("leaf", leafKeys.private, password, chain.toTypedArray())
        }
        val keys = KeyManagerFactory.getInstance(KeyManagerFactory.getDefaultAlgorithm()).apply { init(store, password) }
        val factory = SSLContext.getInstance("TLS").apply { init(keys.keyManagers, null, null) }.socketFactory
        return Entry(factory, chain.first().notAfter.toInstant().minus(Duration.ofDays(1)))
    }

    private companion object {
        const val MAX_NAMES = 512
    }
}
