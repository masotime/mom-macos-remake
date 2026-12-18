"""Exercise bundle reuse without codecs, a graphics device or any Classic data."""
from pathlib import Path
import shutil
import tempfile
import unittest
from unittest.mock import patch

from macos import compact


class Compact(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        root = Path(temp.name)
        self.source = root/'masters'
        self.before = root/'previous'
        self.after = root/'release'
        self.sheet = Path('combat/hdart/pose-01.png')
        self.reel = Path('cinema/study-00.reel')
        for file in [self.sheet, self.reel]:
            p = self.source/file
            p.parent.mkdir(parents=True)
            p.write_bytes(b'master')
        self.enterContext(patch.object(compact, 'GAME', self.source))
        self.enterContext(patch.object(compact, 'compiler'))

        def encode_image(src, dest, recipe):
            dest.write_bytes(src.read_bytes()+b' image')

        def encode_movie(tool, src, movie, cue):
            movie.write_bytes(src.read_bytes()+b' movie')
            cue.write_bytes(b'cue')

        self.picture = self.enterContext(patch.object(compact, 'encode_image', side_effect=encode_image))
        self.movie = self.enterContext(patch.object(compact, 'encode_movie', side_effect=encode_movie))
        self.pack(root/'missing', self.before)
        self.picture.reset_mock()
        self.movie.reset_mock()

    def pack(self, previous, output):
        compact.prepare(output, [self.sheet, self.reel], previous, shutil.copyfile)

    def test_reuse_and_studio_subset(self):
        self.pack(self.before, self.after)
        self.picture.assert_not_called()
        self.movie.assert_not_called()
        studio = self.after.parent/'studio'
        compact.subset(studio, [self.reel], self.after, shutil.copyfile)
        self.assertEqual(set(compact.load_index(studio)['assets']), {str(self.reel)})
        self.assertEqual({p.name for p in (studio/'Art').rglob('*') if p.is_file()},
                         {'study-00.mov', 'study-00.json'})
        self.assertEqual((self.source/self.reel).read_bytes(), b'master')

    def test_changed_source_and_corrupted_cue_are_rebuilt(self):
        (self.source/self.sheet).write_bytes(b'new')
        cue = Path('Art')/self.reel.with_suffix('.json')
        (self.before/cue).write_bytes(b'bad')
        self.pack(self.before, self.after)
        self.picture.assert_called_once()
        self.movie.assert_called_once()
        self.assertEqual((self.after/cue).read_bytes(), b'cue')
        self.assertEqual((self.after/'Art'/self.sheet.with_suffix('.jxl')).read_bytes(), b'new image')

    def test_new_encoder_only_rebuilds_movies(self):
        with patch.object(compact, 'fingerprint', return_value=[compact.VERSION, 'changed']):
            self.pack(self.before, self.after)
        self.picture.assert_not_called()
        self.movie.assert_called_once()

    def test_alpha_and_terrain_are_lossless(self):
        art = Path('skin/wizard.png')
        (self.source/art).parent.mkdir()
        for mode in (6, 3, 0, 2):
            (self.source/art).write_bytes(bytes(25)+bytes([mode]))
            self.assertEqual(compact.recipe(art) == 'painting', mode == 2)
        self.assertNotEqual(compact.recipe(Path('maplib/hdart/land.png')), 'painting')
