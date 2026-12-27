package com.bindnet.node.core.peer

import com.bindnet.node.core.certificates.Certificates
import java.security.KeyStore
import javax.net.ssl.SSLContext
import javax.net.ssl.SSLSocketFactory
import javax.net.ssl.TrustManagerFactory
import javax.net.ssl.X509TrustManager

/** TLS que só aceita a CA recebida no emparelhamento. */
class PeerTrust(ca: String) {
    val manager: X509TrustManager
    val sockets: SSLSocketFactory

    init {
        val store = KeyStore.getInstance(KeyStore.getDefaultType()).apply {
            load(null)
            setCertificateEntry("peer", Certificates.parseCa(ca))
        }
        val trust = TrustManagerFactory.getInstance(TrustManagerFactory.getDefaultAlgorithm()).apply { init(store) }
        manager = trust.trustManagers.filterIsInstance<X509TrustManager>().first()
        sockets = SSLContext.getInstance("TLS").apply { init(null, arrayOf(manager), null) }.socketFactory
    }
}
