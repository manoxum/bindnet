package com.bindnet.node.core.tunnel

/**
 * Rede virtual do celular (198.18.0.0/16, reservada para testes: não colide
 * com redes reais). Cada nome da malha recebe um IP desta rede. Só ela entra no
 * túnel, a não ser com a VPN do servidor, que recebe também a internet.
 */
object VirtualNetwork {
    const val NETWORK = "198.18.0.0"
    const val PREFIX = 16

    /** Endereço do celular no túnel, onde o proxy local escuta. */
    const val LOCAL = "198.18.0.1"

    /** Origem fictícia das ligações entregues ao proxy local. */
    const val PEER = "198.18.0.2"
    const val DNS = "198.18.0.3"

    val network = Ipv4.parse(NETWORK)
    val local = Ipv4.parse(LOCAL)
    val peer = Ipv4.parse(PEER)
    val dns = Ipv4.parse(DNS)

    /** Os nomes começam em 198.18.1.0 e vão até 198.18.254.255. */
    val firstName = network + 0x100
    const val NAME_SLOTS = 254 * 256

    fun contains(address: Int): Boolean = address ushr (32 - PREFIX) == network ushr (32 - PREFIX)

    /** Redes que a VPN do servidor não leva: locais, reservadas e multicast. */
    private val kept = listOf(
        "0.0.0.0" to 8, "10.0.0.0" to 8, "100.64.0.0" to 10, "127.0.0.0" to 8, "169.254.0.0" to 16,
        "172.16.0.0" to 12, "192.168.0.0" to 16, "198.18.0.0" to 15, "224.0.0.0" to 3,
    ).map { (address, prefix) -> Ipv4.parse(address) to prefix }

    /** Toda a internet menos `kept`, em rotas: a rede local continua acessível. */
    fun internetRoutes(address: Int = 0, prefix: Int = 0): List<Pair<Int, Int>> {
        fun covers(outer: Pair<Int, Int>, inner: Pair<Int, Int>) =
            outer.second <= inner.second && (outer.second == 0 || (outer.first xor inner.first) ushr (32 - outer.second) == 0)
        val block = address to prefix
        return when {
            kept.any { covers(it, block) } -> emptyList()
            kept.none { covers(block, it) } -> listOf(block)
            else -> internetRoutes(address, prefix + 1) + internetRoutes(address or (1 shl (31 - prefix)), prefix + 1)
        }
    }
}

/**
 * Tabela nome <-> IP virtual. O IP nasce do hash do nome, para ser quase
 * sempre o mesmo depois de reiniciar o túnel (as apps guardam o DNS algum
 * tempo). Os nomes menos usados saem quando a tabela enche.
 */
class NameTable(private val capacity: Int = 8192) {
    private val byName = object : LinkedHashMap<String, Int>(64, 0.75f, true) {
        override fun removeEldestEntry(eldest: Map.Entry<String, Int>): Boolean {
            if (size <= capacity) return false
            byAddress.remove(eldest.value)
            return true
        }
    }
    private val byAddress = HashMap<Int, String>()

    @Synchronized
    fun addressOf(name: String): Int {
        byName[name]?.let { return it }
        var slot = Math.floorMod(name.hashCode(), VirtualNetwork.NAME_SLOTS)
        while (byAddress.containsKey(VirtualNetwork.firstName + slot)) slot = (slot + 1) % VirtualNetwork.NAME_SLOTS
        val address = VirtualNetwork.firstName + slot
        byAddress[address] = name
        byName[name] = address
        return address
    }

    @Synchronized
    fun nameOf(address: Int): String? = byAddress[address]?.also { byName[it] }
}
