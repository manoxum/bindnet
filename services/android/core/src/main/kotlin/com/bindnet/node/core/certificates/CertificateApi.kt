package com.bindnet.node.core.certificates

import com.bindnet.node.core.pairing.CertificateReply
import com.bindnet.node.core.pairing.CertificateRequest
import com.bindnet.node.core.pairing.Pairing
import com.bindnet.node.core.pairing.PairingClient
import com.bindnet.node.core.pairing.ProtocolJson
import java.security.PublicKey
import java.security.cert.X509Certificate
import java.util.Base64
import kotlinx.serialization.encodeToString

/** Certificado de um nome, assinado pela AC do computador (a que o browser confia). */
fun PairingClient.certificate(pairing: Pairing, name: String, key: PublicKey): X509Certificate {
    val body = ProtocolJson.encodeToString(CertificateRequest(name, Base64.getEncoder().encodeToString(key.encoded))).toByteArray()
    val reply = decode<CertificateReply>(signedCall("POST", "/${pairing.id}/certificate", body, pairing))
    return Certificates.parse(reply.certificate).also { it.verify(Certificates.parseCa(pairing.peerCa).publicKey) }
}
