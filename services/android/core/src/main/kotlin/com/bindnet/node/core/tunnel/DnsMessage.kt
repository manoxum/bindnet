package com.bindnet.node.core.tunnel

/** Pedido DNS com uma pergunta; só o necessário para responder aos nomes da malha. */
class DnsQuery private constructor(private val raw: ByteArray, val name: String, val type: Int, private val questionEnd: Int) {
    /** Resposta com o IP (só em perguntas A); os outros tipos ficam sem dados. */
    fun answer(address: Int, ttl: Int = TTL_SECONDS): ByteArray {
        if (type != TYPE_A) return reply(0, 0)
        val message = reply(0, 1).copyOf(questionEnd + 16)
        Ipv4.put16(message, questionEnd, 0xc00c) // ponteiro para o nome da pergunta
        Ipv4.put16(message, questionEnd + 2, TYPE_A)
        Ipv4.put16(message, questionEnd + 4, CLASS_IN)
        Ipv4.put32(message, questionEnd + 6, ttl)
        Ipv4.put16(message, questionEnd + 10, 4)
        Ipv4.put32(message, questionEnd + 12, address)
        return message
    }

    fun failure(): ByteArray = reply(SERVFAIL, 0)

    private fun reply(code: Int, answers: Int): ByteArray {
        val message = raw.copyOf(questionEnd)
        val recursionDesired = Ipv4.u16(raw, 2) and 0x0100
        Ipv4.put16(message, 2, 0x8080 or recursionDesired or code)
        Ipv4.put16(message, 6, answers)
        Ipv4.put32(message, 8, 0)
        return message
    }

    companion object {
        const val TYPE_A = 1
        private const val CLASS_IN = 1
        private const val SERVFAIL = 2

        /** Curto: ao reiniciar o túnel um nome pode mudar de IP virtual. */
        private const val TTL_SECONDS = 10

        fun parse(raw: ByteArray): DnsQuery? {
            if (raw.size < 17 || Ipv4.u16(raw, 2) and 0xf800 != 0 || Ipv4.u16(raw, 4) != 1) return null
            val labels = mutableListOf<String>()
            var at = 12
            while (true) {
                val length = raw.getOrNull(at)?.toInt()?.and(0xff) ?: return null
                at++
                if (length == 0) break
                if (length > 63 || at + length > raw.size) return null
                labels += String(raw, at, length, Charsets.ISO_8859_1).lowercase()
                at += length
            }
            if (at + 4 > raw.size) return null
            return DnsQuery(raw, labels.joinToString("."), Ipv4.u16(raw, at), at + 4)
        }
    }
}

/**
 * DNS do celular: responde aos nomes que o computador oferece com o IP
 * virtual e encaminha todos os outros para o DNS da rede em uso.
 */
class DnsResponder(
    private val names: NameTable,
    private val offers: (String) -> Boolean,
    private val forward: (query: ByteArray, tcp: Boolean) -> ByteArray?,
) {
    fun respond(raw: ByteArray, tcp: Boolean = false): ByteArray? {
        val query = DnsQuery.parse(raw) ?: return runCatching { forward(raw, tcp) }.getOrNull()
        if (offers(query.name)) return query.answer(names.addressOf(query.name))
        return runCatching { forward(raw, tcp) }.getOrNull() ?: query.failure()
    }
}
