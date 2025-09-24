FMT_UNKNOWN = "unknown"
FMT_PDF = "pdf"
FMT_PS = "ps"
FMT_PCL = "pcl"
FMT_EMF = "emf"


def detect_format(raw_data: bytes) -> str:
    data = raw_data.strip()
    if len(data) < 8:
        return FMT_UNKNOWN
    
    # PDF magic
    if data.startswith(b'%PDF-'):
        return FMT_PDF
    
    # PostScript magic
    if data.startswith(b'%!PS'):
        return FMT_PS
    
    # PCL starts with ESC (0x1B)
    if data[0] == 0x1B:
        return FMT_PCL
    
    # EMF signature
    if b' EMF' in data[:64]:
        return FMT_EMF
    
    return FMT_UNKNOWN