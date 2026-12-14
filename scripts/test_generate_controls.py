"""The generated validators keep wire types and leave business values to the service."""

import unittest

from generate_controls import normalized


class ContractProjectionTest(unittest.TestCase):
    def test_business_limits_stay_out_of_generated_validators(self):
        shape = {"type": "object", "minProperties": 1, "maxProperties": 20, "properties": {
            "plan": {"type": "string", "enum": ["std"], "pattern": "^std$", "minLength": 1, "maxLength": 3},
            "sizes": {"type": "array", "minItems": 1, "maxItems": 2, "uniqueItems": True,
                      "items": {"type": "integer", "minimum": 1, "maximum": 10}},
        }}
        for mode in ("in", "preview"):
            with self.subTest(mode=mode):
                self.assertEqual(normalized(shape, mode), {"type": "object", "properties": {
                    "plan": {"type": "string"}, "sizes": {"type": "array", "items": {"type": "integer"}},
                }})
