package com.bindnet.node.core.files

import com.bindnet.node.core.pairing.Pairing
import com.bindnet.node.core.pairing.PairingClient
import com.bindnet.node.core.pairing.ProtocolJson
import java.io.OutputStream
import java.net.URLEncoder
import kotlinx.serialization.encodeToString
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.RequestBody
import okio.BufferedSink

/** O que o computador tem para este celular. */
fun PairingClient.files(pairing: Pairing): List<PhoneFile> = firstChannel(pairing.route) {
    decode<PhoneFileList>(http.call(it, "GET", "/${pairing.id}/files/shared", pairing = pairing).body).files
}

/** Os outros nós da malha; 404 num computador antigo, 403 sem autorização do dono. */
fun PairingClient.meshNodes(pairing: Pairing): MeshNodes = firstChannel(pairing.route) {
    decode(http.call(it, "GET", "/${pairing.id}/files/nodes", pairing = pairing).body)
}

/** O que outro computador da malha partilha. */
fun PairingClient.nodeFiles(pairing: Pairing, node: String): List<PhoneFile> = firstChannel(pairing.route) {
    decode<PhoneFileList>(http.call(it, "GET", "/${pairing.id}/files/nodes/$node/shared", pairing = pairing).body).files
}

/** Deixa, ou não, os outros nós enviarem ficheiros a este celular. */
fun PairingClient.setMeshVisible(pairing: Pairing, visible: Boolean) {
    val body = ProtocolJson.encodeToString(MeshVisibility(visible)).toByteArray()
    firstChannel(pairing.route) { http.call(it, "POST", "/${pairing.id}/files/visibility", body, pairing) }
}

/** Envia ao computador, onde o dono ainda o tem de aceitar, ou por ele a outro nó (to). */
fun PairingClient.sendFile(pairing: Pairing, file: OutgoingFile, to: String = "", progress: (Long) -> Unit) {
    val target = if (to.isEmpty()) "" else "&to=${URLEncoder.encode(to, "UTF-8")}"
    val query = "?name=${URLEncoder.encode(file.name, "UTF-8")}&size=${file.size}$target"
    firstChannel(pairing.route) { channel ->
        val content = object : RequestBody() {
            override fun contentType() = "application/octet-stream".toMediaType()
            override fun contentLength() = file.size
            override fun writeTo(sink: BufferedSink) {
                file.open().use { it.copyCounting(sink.outputStream(), progress) }
            }
        }
        http.stream(channel, "PUT", "/${pairing.id}/files/inbox", pairing, query, content, file.canonical(to)) {}
    }
}

/** Descarrega um ficheiro, do computador ou de outro nó; se um canal cair a meio, recomeça no seguinte. */
fun PairingClient.fetchFile(pairing: Pairing, id: String, node: String = "", open: () -> OutputStream, progress: (Long) -> Unit) = firstChannel(pairing.route) { channel ->
    val source = if (node.isEmpty()) "shared" else "nodes/$node/shared"
    http.stream(channel, "GET", "/${pairing.id}/files/$source/$id", pairing) { response ->
        open().use { response.body!!.byteStream().copyCounting(it, progress) }
    }
}
