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
        self.assertContains(response, "club/media.js")
        self.assertContains(response, "club/members.js")
        self.assertContains(response, "Все школы")
        self.assertContains(response, "club/ski.mp4")
        self.assertContains(response, "club/sled.mp4")

    def test_no_nested_pages(self):
        self.assertEqual(self.client.get("/demo2/forum/").status_code, 404)


class ClubTopicTests(TestCase):
    def setUp(self):
        from apps.forum.models import ForumCategory, SubForum, Topic

        self.section = SubForum.objects.create(
            category=ForumCategory.objects.create(name="Архив"),
            phpbb_parent_id=1,
            name="Велопоходы",
        )
        self.topic = Topic.objects.create(pk=1294, subforum=self.section, title="Нугуш")

    def test_demo_discussion_pagination(self):
        from apps.forum.models import Post

        Post.objects.bulk_create(
            Post(topic=self.topic, author_username="Ира", text_html=f"Пост {i}")
            for i in range(1, 23)
        )
        first = self.client.get(reverse("demo2-topic"))
        self.assertContains(first, ">Пост 1</div>", count=1)
        self.assertContains(first, "21 комментарий")
        self.assertContains(first, "Пост 21")
        self.assertNotContains(first, "Пост 22")
        response = self.client.get("/demo2/forum/t/1294/?page=2")
        self.assertTemplateUsed(response, "demo/club_topic.html")
        self.assertContains(response, ">Пост 1</div>", count=1)
        self.assertContains(response, "Пост 22")
        self.assertNotContains(response, "Пост 21")
        self.assertContains(response, "#21")
        self.assertContains(response, "Ответить")
        self.assertContains(response, "club/topic.js")
        self.assertNotContains(response, "Архив форума")
        self.assertNotContains(response, "Пост 20")
        self.assertEqual(response.context["contributors"][0]["total"], 22)
        original = self.client.get("/forum/t/1294/")
        self.assertTemplateUsed(original, "forum/topic.html")

    def test_private_topic_requires_login(self):
        self.section.is_private = True
        self.section.save()
        response = self.client.get(reverse("demo2-topic"))
        self.assertRedirects(
            response,
            "/accounts/login/?next=/demo2/forum/t/1294/",
            fetch_redirect_response=False,
        )
