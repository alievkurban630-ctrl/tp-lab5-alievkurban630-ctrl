"""Универсальная сериализация объектов в словарь и обратно.

См. лекцию 5: слайд 13 (сериализация через рефлексию),
слайд 26 (практические примеры сериализации/десериализации).
"""

import datetime
import typing
from typing import Any

# Имена атрибутов, которые не включаются в результат сериализации.
SKIP_FIELDS: set[str] = {"password"}


def to_dict(obj: Any) -> Any:
    """Рекурсивно преобразует объект произвольного типа в структуру из примитивов."""
    if obj is None or isinstance(obj, (int, float, str, bool)):
        return obj

    if isinstance(obj, (datetime.datetime, datetime.date)):
        return obj.isoformat()

    if isinstance(obj, (list, tuple, set)):
        return [to_dict(item) for item in obj]

    if isinstance(obj, dict):
        return {k: to_dict(v) for k, v in obj.items()}

    if hasattr(obj, "__dict__"):
        result: dict[str, Any] = {"__class__": obj.__class__.__name__}
        for name, value in vars(obj).items():
            if name.startswith("_"):
                continue
            if name in SKIP_FIELDS:
                continue
            result[name] = to_dict(value)
        return result

    raise TypeError(f"to_dict: неподдерживаемый тип {type(obj).__name__}")


def from_dict(cls: type, data: dict[str, Any]) -> Any:
    """Восстанавливает объект класса cls из словаря, полученного из to_dict."""
    hints = typing.get_type_hints(cls)
    obj = cls.__new__(cls)

    for field_name, field_type in hints.items():
        if field_name not in data:
            raise KeyError(f"from_dict: отсутствует обязательное поле '{field_name}'")

        value = data[field_name]
        if value is None:
            setattr(obj, field_name, None)
            continue

        if field_type is datetime.datetime:
            if isinstance(value, str):
                setattr(obj, field_name, datetime.datetime.fromisoformat(value))
            else:
                setattr(obj, field_name, value)
            continue

        origin = typing.get_origin(field_type)
        if origin is list:
            args = typing.get_args(field_type)
            elem_type = args[0] if args else Any
            items = []
            for item in value:
                if isinstance(item, dict) and "__class__" in item:
                    try:
                        from python.registry import get_class
                        elem_cls = get_class(item["__class__"])
                    except KeyError:
                        elem_cls = elem_type if isinstance(elem_type, type) else Any
                    items.append(from_dict(elem_cls, item))
                elif isinstance(elem_type, type) and hasattr(elem_type, "__dataclass_fields__"):
                    items.append(from_dict(elem_type, item))
                else:
                    items.append(item)
            setattr(obj, field_name, items)
            continue

        if isinstance(field_type, type) and hasattr(field_type, "__dataclass_fields__"):
            if isinstance(value, dict):
                if "__class__" in value:
                    try:
                        from python.registry import get_class
                        nested_cls = get_class(value["__class__"])
                    except KeyError:
                        nested_cls = field_type
                else:
                    nested_cls = field_type
                setattr(obj, field_name, from_dict(nested_cls, value))
            else:
                setattr(obj, field_name, value)
            continue

        if not isinstance(value, field_type):
            raise TypeError(
                f"from_dict: поле '{field_name}' ожидалось {field_type.__name__}, "
                f"получено {type(value).__name__}"
            )
        setattr(obj, field_name, value)

    return obj