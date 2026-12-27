package com.bindnet.node.ui.pairing

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import com.bindnet.node.ui.design.Icons
import com.bindnet.node.ui.design.PanelHeader
import com.bindnet.node.ui.design.PrimaryButton

@OptIn(ExperimentalMaterial3Api::class)
@Composable
internal fun AddressSheet(busy: Boolean, close: () -> Unit, open: (String) -> Unit) = ModalBottomSheet(close, containerColor = MaterialTheme.colorScheme.surfaceContainer) {
    var address by rememberSaveable { mutableStateOf("") }
    Column(Modifier.padding(horizontal = 20.dp).padding(bottom = 20.dp).navigationBarsPadding().imePadding(), Arrangement.spacedBy(16.dp)) {
        PanelHeader(Icons.Keyboard, "Escrever o endereço", "O IP do computador ou o endereço do gateway.")
        OutlinedTextField(
            address, { address = it }, Modifier.fillMaxWidth(),
            singleLine = true, shape = MaterialTheme.shapes.medium,
            placeholder = { Text("192.168.1.10") },
            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Uri, imeAction = ImeAction.Go),
            keyboardActions = KeyboardActions(onGo = { if (address.isNotBlank()) open(address) }),
        )
        PrimaryButton("Continuar", enabled = !busy && address.isNotBlank()) { open(address) }
    }
}
