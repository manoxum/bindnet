package com.bindnet.node.core.control

import com.bindnet.node.core.pairing.Pairing
import com.bindnet.node.core.pairing.PairingClient
import com.bindnet.node.core.pairing.ProtocolJson
import com.bindnet.node.core.pairing.hexToBytes
import com.bindnet.node.core.pairing.toHex
import com.bindnet.node.core.peer.PeerException
import java.io.IOException
import java.security.SecureRandom
import javax.crypto.Mac
import javax.crypto.SecretKeyFactory
import javax.crypto.spec.PBEKeySpec
import javax.crypto.spec.SecretKeySpec
import kotlinx.serialization.Serializable
import kotlinx.serialization.encodeToString

/** Sessões com acordo próprio (além dos serviços): cada uma tem pedido, validade e fim. */
enum class Session(val path: String, internal val tooOld: String) {
    CONTROL("control", "Atualize o Bindnet do computador para o controlar daqui."),
    DISPLAY("display", "Atualize o Bindnet do computador para usar este celular como ecrã externo."),
}

/** Acordo que dá a chave das ligações: o de controle manda; sem ele, o de ecrã externo. */
fun connectionGrant(control: ControlAgreement?, display: ControlAgreement?, now: Long = System.currentTimeMillis() / 1000): ControlAgreement? =
    listOfNotNull(control, display).firstOrNull { it.active(now) }

/** Acordo de uma sessão com o computador, visto deste celular (phoneView no backend). */
@Serializable
data class ControlAgreement(
    val state: String = NONE,
    val grantId: String = "",
    val mode: String = "",
    val minutes: Int = 0,
    /** Inclui ver o ecrã e ouvir o som. */
    val screen: Boolean = false,
    /** Segundos desde 1970; 0 = enquanto durar o emparelhamento. */
    val expiresAt: Long = 0,
) {
    val pending: Boolean get() = state == PENDING_OUT

    fun active(now: Long = System.currentTimeMillis() / 1000): Boolean = state == ACTIVE && (expiresAt == 0L || now < expiresAt)

    /** Este celular pode usar o rato e o teclado do computador. */
    fun controls(now: Long = System.currentTimeMillis() / 1000): Boolean = active(now) && mode != RECEIVE

    companion object {
        const val NONE = "none"
        const val PENDING_OUT = "pending_out"
        const val ACTIVE = "active"
        const val DECLINED = "declined"

        const val SEND = "send"
        const val RECEIVE = "receive"
    }
}

/** Mensagem assinada de POST /{id}/control e /{id}/display; mode é visto de quem envia. */
@Serializable
internal data class ControlMessage(
    val action: String,
    val grantId: String,
    val mode: String = ControlAgreement.SEND,
    val minutes: Int = 0,
    val screen: Boolean = false,
    /** Só num pedido com a senha do computador; um Bindnet antigo ignora-a. */
    val proof: String = "",
)

/** A mesma conta do computador (accessKey/proofOf no backend): a senha nunca sai daqui. */
fun accessProof(password: String, pairingId: String, grantId: String): String {
    val spec = PBEKeySpec(password.toCharArray(), "bindnet-remote-password:$pairingId".toByteArray(), PASSWORD_ROUNDS, 256)
    val key = SecretKeyFactory.getInstance("PBKDF2WithHmacSHA256").generateSecret(spec).encoded
    val mac = Mac.getInstance("HmacSHA256")
    mac.init(SecretKeySpec(key, "HmacSHA256"))
    return mac.doFinal("bindnet-remote-proof:$grantId".toByteArray()).toHex()
}

private const val PASSWORD_ROUNDS = 200_000

/** Chave de um acordo (controlKey no backend): morre com ele e não assina pedidos do emparelhamento. */
fun controlKey(sharedKey: String, grantId: String): ByteArray {
    val mac = Mac.getInstance("HmacSHA256")
    mac.init(SecretKeySpec(sharedKey.hexToBytes(), "HmacSHA256"))
    return mac.doFinal("bindnet-control-v1:$grantId".toByteArray())
}

fun PairingClient.controlAgreement(pairing: Pairing, session: Session = Session.CONTROL): ControlAgreement = known(session) {
    ProtocolJson.decodeFromString(String(signedCall("GET", "/${pairing.id}/${session.path}", null, pairing), Charsets.UTF_8))
}

/** Pede para controlar o computador; sem a senha, o dono responde no painel. */
fun PairingClient.requestControl(pairing: Pairing, minutes: Int, screen: Boolean, password: String = "") {
    val grantId = newGrantId()
    val proof = if (password.isEmpty()) "" else accessProof(password, pairing.id, grantId)
    send(pairing, Session.CONTROL, ControlMessage("request", grantId, minutes = minutes, screen = screen, proof = proof))
}

/** Pede para este celular ser ecrã externo do computador: não dá controle nenhum. */
fun PairingClient.requestDisplay(pairing: Pairing, minutes: Int) =
    send(pairing, Session.DISPLAY, ControlMessage("request", newGrantId(), mode = ControlAgreement.RECEIVE, minutes = minutes, screen = true))

/** Cancela o pedido ou encerra o acordo. */
fun PairingClient.endControl(pairing: Pairing, agreement: ControlAgreement, session: Session = Session.CONTROL) =
    send(pairing, session, ControlMessage("end", agreement.grantId))

private fun newGrantId() = ByteArray(16).also(SecureRandom()::nextBytes).toHex()

private fun PairingClient.send(pairing: Pairing, session: Session, message: ControlMessage) = known(session) {
    val body = ProtocolJson.encodeToString(message).toByteArray()
    firstChannel(pairing.route) { http.call(it, "POST", "/${pairing.id}/${session.path}", body, pairing) }
    Unit
}

private fun <T> known(session: Session, call: () -> T): T = try {
    call()
} catch (error: PeerException) {
    throw if (error.status == 404 || error.status == 405) IOException(session.tooOld) else error
}
