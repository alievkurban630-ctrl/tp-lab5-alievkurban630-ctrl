"""Реестр сериализуемых классов и метакласс SerializableMeta.

См. лекцию 5: слайд 7 (регистрация классов), слайд 8 (модификация классов),
слайд 9 (практические примеры метаклассов).
"""

from typing import Any

# Глобальный реестр: имя класса -> класс.
REGISTRY: dict[str, type] = {}


class SerializableMeta(type):
    """Метакласс: регистрирует классы в REGISTRY и добавляет метод to_dict."""

    def __new__(mcs, name: str, bases: tuple, namespace: dict, **kwargs):
        from python.serializers import to_dict as _serializer_to_dict

        if "to_dict" not in namespace:
            def _to_dict(self: Any) -> Any:
                return _serializer_to_dict(self)
            namespace["to_dict"] = _to_dict

        cls = super().__new__(mcs, name, bases, namespace, **kwargs)
        REGISTRY[name] = cls
        return cls


def get_class(name: str) -> type:
    """Возвращает класс из реестра по имени."""
    if name not in REGISTRY:
        raise KeyError(f"Класс '{name}' не зарегистрирован в REGISTRY")
    return REGISTRY[name]


def registered_classes() -> dict[str, type]:
    """Возвращает копию реестра."""
    return dict(REGISTRY)


class Serializable:
    """Альтернатива метаклассу: регистрация через __init_subclass__."""

    def __init_subclass__(cls, **kwargs):
        super().__init_subclass__(**kwargs)
        from python.serializers import to_dict as _serializer_to_dict
        if "to_dict" not in cls.__dict__:
            cls.to_dict = lambda self: _serializer_to_dict(self)
        REGISTRY[cls.__name__] = cls