package com.bindnet.node.model

import androidx.lifecycle.viewModelScope
import com.bindnet.node.core.portal.PortalCode
import com.bindnet.node.core.portal.markRead
import com.bindnet.node.core.portal.redeemVoucher
import com.bindnet.node.core.vpn.requestVpn
import com.bindnet.node.state.checkChannels
import com.bindnet.node.state.markRead
import com.bindnet.node.state.redeemVoucher
import com.bindnet.node.state.refreshPortal
import com.bindnet.node.state.requestVpn
import com.bindnet.node.vpn.BindnetVpnService
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

fun NodeViewModel.refreshPortal() {
    viewModelScope.launch(Dispatchers.IO) { loadPortal() }
}

/** Código escrito ou lido por QR no portal. */
fun NodeViewModel.redeem(text: String) {
    val voucher = PortalCode.parse(text) as? PortalCode.Voucher ?: return say("Este código não é de um voucher (XXXX-XXXX-XXXX).")
    work {
        node.redeemVoucher(voucher.code)
        say("Voucher resgatado: o crédito já está disponível.")
    }
}

fun NodeViewModel.markRead(message: String) = work { node.markRead(message) }

fun NodeViewModel.setHidden(hidden: Boolean) {
    viewModelScope.launch(Dispatchers.IO) { node.setHidden(hidden) }
}

fun NodeViewModel.checkChannels() {
    if (node.channels.value.checking) return
    viewModelScope.launch(Dispatchers.IO) { node.checkChannels() }
}

fun NodeViewModel.refreshVpn() {
    viewModelScope.launch(Dispatchers.IO) { loadVpnGrant() }
}

fun NodeViewModel.requestVpn(country: String) = work { node.requestVpn(country) }

fun NodeViewModel.setServerVpn(on: Boolean) = work {
    node.setServerVpn(on)
    if (BindnetVpnService.connection.value.running) BindnetVpnService.start(getApplication())
    else if (on) mutable.update { it.copy(connectNow = true) }
}

fun NodeViewModel.toggleFavorite(name: String) {
    viewModelScope.launch(Dispatchers.IO) { node.toggleFavorite(name) }
}
