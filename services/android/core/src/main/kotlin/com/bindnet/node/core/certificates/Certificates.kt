package com.bindnet.node.core.certificates

import java.io.ByteArrayInputStream
import java.math.BigInteger
import java.security.KeyPair
import java.security.PrivateKey
import java.security.PublicKey
import java.security.SecureRandom
import java.security.cert.CertificateFactory
import java.security.cert.X509Certificate
import java.time.Duration
import java.time.Instant
import java.util.Base64
import java.util.Date
import javax.security.auth.x500.X500Principal
import org.bouncycastle.asn1.x500.X500NameBuilder
import org.bouncycastle.asn1.x500.style.BCStyle
import org.bouncycastle.asn1.x509.BasicConstraints
import org.bouncycastle.asn1.x509.Extension
import org.bouncycastle.asn1.x509.KeyUsage
import org.bouncycastle.cert.jcajce.JcaX509ExtensionUtils
import org.bouncycastle.cert.jcajce.JcaX509v3CertificateBuilder
import org.bouncycastle.operator.jcajce.JcaContentSignerBuilder

/** Certificados X.509: a identidade deste celular na malha e os do computador. */
object Certificates {
    private const val SIGNATURE = "SHA256withECDSA"

    fun parse(pem: String): X509Certificate =
        CertificateFactory.getInstance("X.509").generateCertificate(ByteArrayInputStream(pem.toByteArray())) as X509Certificate

    fun parseCa(pem: String): X509Certificate {
        val certificate = runCatching { parse(pem) }.getOrNull()
        require(certificate != null && certificate.basicConstraints >= 0) { "CA do outro Bindnet inválida" }
        return certificate
    }

    fun toPem(certificate: X509Certificate): String {
        val body = Base64.getMimeEncoder(64, "\n".toByteArray()).encodeToString(certificate.encoded)
        return "-----BEGIN CERTIFICATE-----\n$body\n-----END CERTIFICATE-----\n"
    }

    /** Identidade deste celular no emparelhamento (a chave pode viver no Android Keystore). */
    fun createCa(commonName: String, keys: KeyPair, now: Instant = Instant.now()): X509Certificate {
        val name = X500NameBuilder(BCStyle.INSTANCE).addRDN(BCStyle.CN, commonName).addRDN(BCStyle.O, "Bindnet").build()
        val subject = X500Principal(name.encoded)
        val builder = builder(subject, subject, keys.public, now, Duration.ofDays(3650))
            .addExtension(Extension.basicConstraints, true, BasicConstraints(0))
            .addExtension(Extension.keyUsage, true, KeyUsage(KeyUsage.keyCertSign or KeyUsage.cRLSign))
            .addExtension(Extension.subjectKeyIdentifier, false, JcaX509ExtensionUtils().createSubjectKeyIdentifier(keys.public))
        return sign(builder, keys.private)
    }

    private fun builder(issuer: X500Principal, subject: X500Principal, key: PublicKey, now: Instant, validity: Duration) =
        JcaX509v3CertificateBuilder(
            issuer,
            BigInteger(127, SecureRandom()).add(BigInteger.ONE),
            Date.from(now.minus(Duration.ofDays(1))),
            Date.from(now.plus(validity)),
            subject,
            key,
        )

    private fun sign(builder: org.bouncycastle.cert.X509v3CertificateBuilder, key: PrivateKey): X509Certificate {
        val der = builder.build(JcaContentSignerBuilder(SIGNATURE).build(key)).encoded
        return CertificateFactory.getInstance("X.509").generateCertificate(ByteArrayInputStream(der)) as X509Certificate
    }
}
