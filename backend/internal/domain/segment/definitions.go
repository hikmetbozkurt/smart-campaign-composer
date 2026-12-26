package segment

const (
	allUsersDescription = "Bütün kullanıcılar."
	decimalSeparator    = ","
)

// conditionDefinitions is the complete list of allowed conditions, with the text the marketer reads.
// A condition that is not here is rejected.
var conditionDefinitions = map[ConditionType]conditionDefinition{
	{Field: FieldCity, Operator: OperatorIn}:    {valueCities, "Şehir: %s."},
	{Field: FieldCity, Operator: OperatorNotIn}: {valueCities, "Şu şehirler hariç: %s."},

	{Event: EventCartAdded, Operator: OperatorWithinDays}:    {valueDays, "Son %s günde sepete ekledi."},
	{Event: EventCartAdded, Operator: OperatorNotWithinDays}: {valueDays, "Son %s günde sepete eklemedi."},
	{Event: EventPurchase, Operator: OperatorWithinDays}:     {valueDays, "Son %s günde satın aldı."},
	{Event: EventPurchase, Operator: OperatorNotWithinDays}:  {valueDays, "Son %s günde satın almadı."},
	{Event: EventCartAdded, Operator: OperatorLatestWithoutSubsequentEvent, SubsequentEvent: EventPurchase}: {
		valueDays, "Son %s günde sepete ekledi, sonrasında satın almadı."},

	{Field: FieldPurchaseCount, Operator: OperatorAtLeast}: {valueCount, "En az %s kez satın aldı."},
	{Field: FieldPurchaseCount, Operator: OperatorAtMost}:  {valueCount, "En fazla %s kez satın aldı."},
	{Field: FieldTotalSpent, Operator: OperatorAtLeast}:    {valueAmount, "Toplam harcaması en az %s TL."},
	{Field: FieldTotalSpent, Operator: OperatorAtMost}:     {valueAmount, "Toplam harcaması en fazla %s TL."},

	{Field: FieldRegisteredAt, Operator: OperatorWithinDays}:    {valueDays, "Son %s günde kayıt oldu."},
	{Field: FieldRegisteredAt, Operator: OperatorNotWithinDays}: {valueDays, "Kaydı %s günden eski."},
}
