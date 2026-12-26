from django.test import TestCase
from django.urls import reverse


class IndexViewTests(TestCase):
    def test_returns_200(self):
        self.assertEqual(self.client.get(reverse("demo-index")).status_code, 200)

    def test_uses_correct_template(self):
        self.assertTemplateUsed(
            self.client.get(reverse("demo-index")), "demo/index.html"
        )


class ForumViewTests(TestCase):
    def test_returns_200(self):
        self.assertEqual(self.client.get(reverse("demo-forum")).status_code, 200)

    def test_uses_correct_template(self):
        self.assertTemplateUsed(
            self.client.get(reverse("demo-forum")), "demo/forum.html"
        )


class MembersViewTests(TestCase):
    def test_returns_200(self):
        self.assertEqual(self.client.get(reverse("demo-members")).status_code, 200)

    def test_uses_correct_template(self):
        self.assertTemplateUsed(
            self.client.get(reverse("demo-members")), "demo/members.html"
        )


class ClubHomeTests(TestCase):
    databases = set()

    def test_club_home(self):
        response = self.client.get("/demo2/")
        self.assertTemplateUsed(response, "demo/club.html")
        self.assertContains(response, "Ближайшие события")
        self.assertContains(response, "club/home.js")

    def test_no_nested_pages(self):
        self.assertEqual(self.client.get("/demo2/forum/").status_code, 404)
