#!/usr/bin/env python3
"""Offline checks for the release-key selection in techo5lib."""
import base64
import os
import sys
import unittest
from unittest.mock import patch

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import techo5lib  # noqa: E402


class VerifyManifestKey(unittest.TestCase):
    def test_supplied_key_is_used(self):
        raw_key = bytes(range(32))
        key = base64.b64encode(raw_key).decode()
        signature = base64.b64encode(b's' * 64).decode()
        with patch.object(techo5lib, 'ed25519_verify', return_value=True) as verify:
            techo5lib.verify_manifest(b'{}', signature, key)
        verify.assert_called_once()
        self.assertEqual(verify.call_args[0][0], raw_key)

    def test_default_key_remains_upstream(self):
        signature = base64.b64encode(b's' * 64).decode()
        with patch.object(techo5lib, 'ed25519_verify', return_value=True) as verify:
            techo5lib.verify_manifest(b'{}', signature)
        verify.assert_called_once()
        self.assertEqual(verify.call_args[0][0], base64.b64decode(techo5lib.RELEASE_KEY))


if __name__ == '__main__':
    unittest.main()
