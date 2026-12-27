package com.bindnet.node.core.peer

import com.bindnet.node.core.pairing.Pairing
import java.net.ConnectException
import java.net.NoRouteToHostException
import java.net.SocketTimeoutException
import java.net.UnknownHostException
import java.util.concurrent.Callable
import java.util.concurrent.ExecutorService
import javax.net.ssl.SSLException

/** Resultado do último teste a um canal; millis só quando funciona. */
data class ChannelHealth(val channel: String, val millis: Long? = null, val reason: String = "") {
    val working: Boolean get() = millis != null
}

/** Testa todos os canais ao mesmo tempo; attempt devolve o tempo ou falha. */
class ChannelProbe(private val pool: ExecutorService, private val attempt: (String, Pairing) -> Long) {
    fun check(pairing: Pairing): List<ChannelHealth> = pairing.route.map { channel ->
        pool.submit(Callable {
            try {
                ChannelHealth(channel, millis = attempt(channel, pairing))
            } catch (error: Exception) {
                ChannelHealth(channel, reason = explain(error))
            }
        })
    }.map { it.get() }

    companion object {
        /** Motivo em palavras de quem usa o app, pela causa de origem. */
        fun explain(error: Throwable): String {
            val causes = generateSequence(error) { it.cause }.take(6).toList()
            return when {
                causes.any { it is PeerException } -> "O computador recusou: ${causes.first { it is PeerException }.message}"
                causes.any { it is SSLException } -> "Respondeu outro equipamento (certificado diferente)"
                causes.any { it is UnknownHostException } -> "Endereço não encontrado"
                causes.any { it is SocketTimeoutException || it is NoRouteToHostException } -> "Sem resposta nesta rede"
                causes.any { it is ConnectException } -> "Não foi possível ligar nesta rede"
                else -> error.message ?: "Sem resposta"
            }
        }
    }
}
