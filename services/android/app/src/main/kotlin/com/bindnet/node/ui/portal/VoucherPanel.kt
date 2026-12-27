package com.bindnet.node.ui.portal

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.FilledTonalIconButton
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.unit.dp
import com.bindnet.node.model.redeem
import com.bindnet.node.ui.design.Icons
import com.bindnet.node.ui.design.Panel
import com.bindnet.node.ui.design.PanelHeader
import com.bindnet.node.ui.design.PrimaryButton

@Composable
internal fun VoucherPanel(busy: Boolean, redeem: (String) -> Unit, scan: () -> Unit) = Panel {
    var code by rememberSaveable { mutableStateOf("") }
    val send = { redeem(code); code = "" }
    PanelHeader(Icons.Ticket, "Adicionar crédito", "Escreva o código do voucher ou leia o QR do cartão.")
    Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
        OutlinedTextField(
            code, { code = it.take(20) }, Modifier.weight(1f),
            placeholder = { Text("XXXX-XXXX-XXXX") }, singleLine = true, shape = MaterialTheme.shapes.medium,
            textStyle = MaterialTheme.typography.titleMedium.copy(fontFamily = FontFamily.Monospace),
            keyboardOptions = KeyboardOptions(KeyboardCapitalization.Characters, autoCorrectEnabled = false, imeAction = ImeAction.Done),
            keyboardActions = KeyboardActions(onDone = { if (code.isNotBlank() && !busy) send() }),
        )
        FilledTonalIconButton(scan, Modifier.size(54.dp), enabled = !busy, shape = MaterialTheme.shapes.medium) {
            Icon(Icons.QrCode, "Ler QR do voucher", Modifier.size(22.dp))
        }
    }
    PrimaryButton("Resgatar crédito", Icons.Ticket, enabled = !busy && code.isNotBlank(), onClick = send)
}
