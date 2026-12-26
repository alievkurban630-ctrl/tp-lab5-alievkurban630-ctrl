"""Универсальный валидатор объектов по аннотациям типов.

См. лекцию 5: слайд 14 (рефлексия для валидации).
"""

import datetime
import typing
from typing import Any


class ValidationError(Exception):
    """Исключение валидации."""

    def __init__(self, field: str, message: str) -> None:
        self.field = field
        self.message = message
        super().__init__(f"{field}: {message}" if field else message)


def _check_value(value: Any, expected: Any, path: str, errors: list[str]) -> None:
    """Рекурсивно проверяет значение value на соответствие типу expected."""
    if expected is Any:
        return

    origin = typing.get_origin(expected)
    if origin is list:
        if not isinstance(value, list):
            errors.append(f"{path}: ожидался list, получен {type(value).__name__}")
            return
        args = typing.get_args(expected)
        elem_type = args[0] if args else Any
        for i, item in enumerate(value):
            _check_value(item, elem_type, f"{path}[{i}]", errors)
        return

    if expected is datetime.datetime:
        if not isinstance(value, datetime.datetime):
            errors.append(f"{path}: ожидался datetime, получен {type(value).__name__}")
        return

    if expected is bool:
        if not isinstance(value, bool):
            errors.append(f"{path}: ожидался bool, получен {type(value).__name__}")
        return
    if expected is int:
        if isinstance(value, bool) or not isinstance(value, int):
            errors.append(f"{path}: ожидался int, получен {type(value).__name__}")
        return

    if isinstance(expected, type) and hasattr(expected, "__dataclass_fields__"):
        if not isinstance(value, expected):
            errors.append(f"{path}: ожидался {expected.__name__}, получен {type(value).__name__}")
            return
        errors.extend(validate(value))
        return

    if isinstance(expected, type):
        if not isinstance(value, expected):
            errors.append(f"{path}: ожидался {expected.__name__}, получен {type(value).__name__}")


def validate(obj: Any) -> list[str]:
    """Проверяет атрибуты объекта obj на соответствие аннотациям типов."""
    errors: list[str] = []
    hints = typing.get_type_hints(type(obj))
    cls_name = type(obj).__name__

    for field_name, field_type in hints.items():
        if not hasattr(obj, field_name):
            errors.append(f"{cls_name}.{field_name}: атрибут отсутствует")
            continue
        value = getattr(obj, field_name)
        _check_value(value, field_type, f"{cls_name}.{field_name}", errors)

    return errors


def validate_or_raise(obj: Any) -> None:
    """Выбрасывает ValidationError, если validate(obj) вернул непустой список."""
    errors = validate(obj)
    if errors:
        raise ValidationError("", "; ".join(errors))