class DateTimeHelper {
  DateTimeHelper._();

  static String formatForBackend(DateTime dateTime) {
    // Pastikan menggunakan local time (WIB/Jakarta)
    final localDateTime = dateTime.toLocal();
    
    // Get ISO string
    String isoString = localDateTime.toIso8601String();
    
    // Jika sudah ada timezone, return as is
    if (isoString.contains('+') || isoString.endsWith('Z')) {
      return isoString;
    }
    
    if (isoString.contains('.')) {
      isoString = isoString.split('.')[0];
    }
    
    return '$isoString+07:00';
  }

  /// Parse DateTime dari backend response
  static DateTime parseFromBackend(String dateTimeString) {
    return DateTime.parse(dateTimeString);
  }
}