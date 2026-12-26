from python.models import Address, Product, User
from python.serializers import to_dict, from_dict
from python.validators import validate, validate_or_raise, ValidationError

u = User(
    "Анна", "anna@mail.ru",
    Address("Ставрополь", "Ленина", "1"),
    products=[Product("Кофе", 350.0, Address("Москва", "Тверская", "7"))],
)
d = to_dict(u)
print("to_dict:", d)
u2 = from_dict(User, d)
print("from_dict:", u2.name, u2.address.city, u2.products[0].name)

bad = User(None, 123, Address("Ставрополь", "Ленина", "1"))
print("validate bad:", validate(bad))
print("validate ok:", validate(u))
try:
    validate_or_raise(bad)
except ValidationError as e:
    print("ValidationError:", e)