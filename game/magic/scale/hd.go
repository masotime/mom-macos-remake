package scale

// HD is enabled only by the 1440p edition. Ordinary builds and tools keep
// their own scale and continue to use the unmodified LBX artwork.
var HD bool

// Wide distinguishes the reflowed world view from centered legacy dialogs.
// During Update it describes the last frame, which received the input.
var Wide bool

const HDWidth, HDHeight = 2560, 1440
const PanelX, PanelY = (HDWidth - 7*320) / 2, (HDHeight - 7*200) / 2
